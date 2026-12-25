// Command borrowing serves borrowing sheets and external borrowers (encrypted identity data),
// and runs the reminder, erasure and retention jobs.
package main

import (
	"context"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/blindindex"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/cryptox/barbican"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/s3x"
	"github.com/Atelier-Epita/intranet/pkg/service"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/api"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/blob"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/config"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/consumer"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/person"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/store"
)

func main() { service.Main(store.Service, run) }

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	// Without signer, vision and electronic signature are disabled.
	var signer *principal.Signer
	if cfg.SigningKey != "" {
		if signer, err = principal.NewSigner(cfg.SigningKey); err != nil {
			return err
		}
	}
	kek, err := barbican.Load(ctx, cfg.KEK)
	if err != nil {
		return err
	}
	app, err := service.Start(ctx, cfg.Backend)
	if err != nil {
		return err
	}
	defer app.Close()
	if signer == nil {
		app.Log.Warn("PRINCIPAL_SIGNING_KEY not set: identity extraction, QR detection and electronic signature disabled")
	}
	st := store.New(app.Mongo, app.DB)
	if err := st.EnsureIndexes(ctx); err != nil {
		return err
	}
	if n, err := st.DropEventContacts(ctx, ""); err != nil {
		return err
	} else if n > 0 {
		app.Log.Info("contacts removed from the stored events", "count", n)
	}

	s3c := s3x.New(cfg.S3)
	app.Server.AddCheck("s3", s3c.Ping(cfg.IdentityBucket))
	keys := cryptox.NewKeyring(app.DB, kek)
	index := blindindex.New(cfg.SearchKey)
	vision := clients.NewVision(cfg.VisionURL, signer)
	persons := &person.Service{
		Store: st, Keys: keys, Index: index, MaxPhotoBytes: cfg.MaxPhotoBytes, Log: app.Log,
		Blobs:          &blob.S3{Client: s3c, Bucket: cfg.IdentityBucket, MaxBytes: 2*cfg.MaxPhotoBytes + 1024},
		PhotoRetention: cfg.PhotoRetention, ArchiveRetention: cfg.ArchiveRetention,
	}
	sheets := &sheet.Service{
		Store: st, Keys: keys, Persons: persons, Index: index, Log: app.Log,
		Inventory: clients.NewInventory(cfg.InventoryURL), Files: svcclient.NewFiles(cfg.FilesURL, cfg.MaxPhotoBytes),
		Members: clients.NewMembers(cfg.MembersURL), Signed: clients.NewSignedFiles(cfg.FilesURL, signer), SignedYears: cfg.SignedYears,
		Vision: vision, Signatures: signing.New(cfg.SignaturesURL, "borrowing", signer), SignedRedirect: cfg.SignedRedirect,
	}
	(&api.Handler{
		Sheets: sheets, Persons: persons, Vision: vision, Authz: authzclient.New(cfg.AuthzURL), MaxPhotoBytes: cfg.MaxPhotoBytes,
	}).Register(app.Server.Engine)

	app.Consume("borrowing-erasure", []string{consumer.MemberTopic}, consumer.Erasures(sheets, app.Log))
	app.Consume("borrowing-signing", []string{signing.Topic}, signing.Handler(map[string]func(context.Context, signing.Envelope) error{
		sheet.EnvelopeKind: func(ctx context.Context, env signing.Envelope) error {
			_, err := sheets.Apply(ctx, env)
			return err
		},
	}, app.Log))
	offsets := sheet.ReminderOffsets{DueSoon: cfg.DueSoon, OverdueAfter: cfg.OverdueAfter}
	remind := func(ctx context.Context) (int, error) { return sheets.SendReminders(ctx, offsets) }
	app.Every("borrowing-reminders", cfg.JobInterval, "reminders sent", remind)
	app.Every("borrowing-erasures", cfg.JobInterval, "deferred erasures completed", sheets.ErasePending)
	abandon := func(ctx context.Context) (int, error) { return sheets.CancelAbandoned(ctx, cfg.DraftRetention) }
	app.Every("borrowing-abandoned", cfg.JobInterval, "abandoned sheets cancelled", abandon)
	app.Every("borrowing-settle", cfg.JobInterval, "person retentions started", persons.SettleHeld)
	app.Every("borrowing-archive", cfg.JobInterval, "persons archived", persons.ArchiveDue)
	app.Every("borrowing-rewrap", cryptox.RewrapInterval, "data keys rewrapped", keys.Rewrap)
	app.Every("borrowing-shred", cfg.JobInterval, "persons shredded", persons.ShredDue)
	app.Every("borrowing-signed-copies", cfg.JobInterval, "expired signed copies deleted", sheets.PurgeSigned)
	return app.Run(ctx)
}
