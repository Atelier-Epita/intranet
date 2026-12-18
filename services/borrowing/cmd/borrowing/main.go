// Command borrowing serves borrowing sheets and external borrowers (encrypted identity data),
// and runs the reminder, erasure and retention jobs.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/cryptox/barbican"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/pkg/lease"
	"github.com/Atelier-Epita/intranet/pkg/logging"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/s3x"
	"github.com/Atelier-Epita/intranet/pkg/telemetry"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/api"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/blob"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/config"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/erasure"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/jobs"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/person"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/search"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/signing"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/store"
)

func main() {
	if err := run(); err != nil {
		slog.Error("borrowing stopped", "err", err)
		os.Exit(1)
	}
}

func loadKEK(ctx context.Context, s cryptox.KEKSettings) (cryptox.KEK, error) {
	if s.Source == "barbican" {
		return barbican.LoadKEK(ctx, barbican.Config{AuthURL: s.BarbicanAuthURL, CredentialID: s.BarbicanCredID,
			Secret: s.BarbicanSecret, Region: s.BarbicanRegion, SecretID: s.BarbicanSecretID})
	}
	return cryptox.NewAESKEKFromBase64(s.EnvKey)
}

// serviceSigner returns the service principal signer, nil (vision and electronic signature
// disabled) without key.
func serviceSigner(cfg config.Config, log *slog.Logger) (*principal.Signer, error) {
	if cfg.SigningKey == "" {
		log.Warn("PRINCIPAL_SIGNING_KEY not set: identity extraction, QR detection and electronic signature disabled")
		return nil, nil
	}
	return principal.NewSigner(cfg.SigningKey)
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logging.New(cfg.Service, cfg.LogLevel)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	shutdown, err := telemetry.Setup(ctx, cfg.Common)
	if err != nil {
		return err
	}
	defer func() { _ = shutdown(context.Background()) }()

	client, db, err := mongox.Connect(ctx, mongox.Config{URI: cfg.MongoURI, Database: cfg.MongoDatabase})
	if err != nil {
		return err
	}
	defer func() { _ = client.Disconnect(context.Background()) }()
	st := store.New(client, db)
	if err := st.EnsureIndexes(ctx); err != nil {
		return err
	}
	kek, err := loadKEK(ctx, cfg.KEK)
	if err != nil {
		return err
	}
	verifier, err := principal.NewVerifier(cfg.PrincipalKey)
	if err != nil {
		return err
	}
	signer, err := serviceSigner(cfg, log)
	if err != nil {
		return err
	}
	s3c := s3x.New(cfg.S3)
	keys := cryptox.NewKeyring(db, kek)
	index := search.New(cfg.SearchKey)
	hc := clients.NewHTTP(30 * time.Second)
	vision := &clients.Vision{BaseURL: cfg.VisionURL, HTTP: clients.NewHTTP(60 * time.Second), Signer: signer}
	persons := &person.Service{
		Store: st, Keys: keys, Index: index, MaxPhotoBytes: cfg.MaxPhotoBytes, Log: log,
		Blobs:          &blob.S3{Client: s3c, Bucket: cfg.IdentityBucket, MaxBytes: 2*cfg.MaxPhotoBytes + 1024},
		PhotoRetention: cfg.PhotoRetention, ArchiveRetention: cfg.ArchiveRetention,
	}
	sheets := &sheet.Service{
		Store: st, Keys: keys, Persons: persons, Index: index, MaxPhotoBytes: cfg.MaxPhotoBytes, Log: log,
		Inventory: &clients.Inventory{BaseURL: cfg.InventoryURL, HTTP: hc},
		Files:     &clients.Files{BaseURL: cfg.FilesURL, HTTP: hc}, Vision: vision,
		Signatures:     &clients.Signatures{BaseURL: cfg.SignaturesURL, HTTP: hc, Signer: signer},
		SignedRedirect: cfg.SignedRedirect,
	}

	kcfg := kafkax.Config{Brokers: cfg.KafkaBrokers, ClientID: cfg.Service}
	producer, err := kafkax.NewProducer(kcfg)
	if err != nil {
		return err
	}
	defer producer.Close()
	cons, err := kafkax.NewConsumer(kcfg, "borrowing-erasure", []string{erasure.Topic}, erasure.Handler(sheets, log), log)
	if err != nil {
		return err
	}
	signs, err := kafkax.NewConsumer(kcfg, "borrowing-signing", []string{signing.Topic}, signing.Handler(sheets, log), log)
	if err != nil {
		return err
	}

	srv := httpx.New(cfg.Common, log)
	srv.AddCheck("mongo", mongox.Ping(client))
	srv.AddCheck("kafka", producer.Ping)
	srv.AddCheck("s3", s3c.Ping(cfg.IdentityBucket))
	srv.Engine.Use(principal.Middleware(verifier))
	(&api.Handler{
		Sheets: sheets, Persons: persons, Vision: vision, Authz: authzclient.New(cfg.AuthzURL),
		MaxPhotoBytes: cfg.MaxPhotoBytes,
	}).Register(srv.Engine)

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return srv.Run(ctx) })
	g.Go(func() error { return outbox.NewRelay(db, producer, log).Run(ctx) })
	g.Go(func() error { return cons.Run(ctx) })
	g.Go(func() error { return signs.Run(ctx) })
	offsets := sheet.ReminderOffsets{DueSoon: cfg.DueSoon, OverdueAfter: cfg.OverdueAfter}
	for _, j := range jobs.All(sheets, persons, offsets) {
		g.Go(func() error {
			lease.RunEvery(ctx, lease.New(db, j.Name, 2*cfg.JobInterval), cfg.JobInterval, log, jobs.Func(j, log))
			return nil
		})
	}
	return g.Wait()
}
