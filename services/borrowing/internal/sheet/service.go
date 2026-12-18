package sheet

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/person"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/search"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/store"
)

// Inventory reads items with the caller principal.
type Inventory interface {
	Item(ctx context.Context, id string) (clients.Item, error)
	Resolve(ctx context.Context, code string) (clients.Item, error)
}

// Files reads sheet attachments with the caller principal.
type Files interface {
	Get(ctx context.Context, id string) (clients.File, error)
	Download(ctx context.Context, id string, maxBytes int64) ([]byte, error)
}

// Vision detects QR codes.
type Vision interface {
	DetectQR(ctx context.Context, imgs []clients.Image) ([]clients.Code, error)
}

// Signatures sends sheets for electronic signature.
type Signatures interface {
	Create(ctx context.Context, in clients.NewEnvelope) (clients.Envelope, error)
	Get(ctx context.Context, id string) (clients.Envelope, error)
	Sync(ctx context.Context, id string) (clients.Envelope, error)
	Cancel(ctx context.Context, id string) (clients.Envelope, error)
}

// Service handles sheet commands and queries.
type Service struct {
	Store      *store.Store
	Keys       person.Keyring
	Persons    *person.Service
	Inventory  Inventory
	Files      Files
	Vision     Vision
	Signatures Signatures
	// SignedRedirect is where Documenso sends the signer after signing ({id} = sheet ID); empty
	// keeps Documenso's own page.
	SignedRedirect string
	Index          *search.Index
	MaxPhotoBytes  int64
	Log            *slog.Logger
	Now            func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

var errNotFound = problem.NotFound("sheet_not_found", "sheet not found")

func unavailable(err error) error { return problem.Unavailable("sheet store unavailable").Wrap(err) }

// Load returns the sheet state or a not found problem.
func (s *Service) Load(ctx context.Context, id string) (Sheet, error) {
	if !ids.Valid(id) {
		return Sheet{}, errNotFound
	}
	sh, found, err := store.Get[Sheet](ctx, s.Store.Sheets, id)
	switch {
	case err != nil:
		return sh, unavailable(err)
	case !found:
		return sh, errNotFound
	}
	return sh, nil
}

// save commits events and the new state; sh.Version is updated.
func (s *Service) save(ctx context.Context, sh *Sheet, expected int64, action string, changes ...eventstore.Change) error {
	sh.UpdatedAt = s.now()
	for _, l := range []*[]string{&sh.ItemIDs, &sh.CheckoutPhotoIDs, &sh.SearchTerms} {
		if *l == nil {
			*l = []string{}
		}
	}
	if sh.Returns == nil {
		sh.Returns = []Return{}
	}
	rec := store.Record(ctx, "borrowing.sheet."+action, sh.ARN().String())
	if sh.Borrower.PersonID != "" {
		rec = rec.WithRef("person", person.ARN(sh.Borrower.PersonID).String())
	}
	v, err := s.Store.Events.Save(ctx, eventstore.Commit{
		AggregateType: "sheet", AggregateID: sh.ID, Site: sh.SiteID, ExpectedVersion: expected, Changes: changes,
		State: sh, StateColl: s.Store.Sheets, Audit: []audit.Record{rec},
	})
	if errors.Is(err, eventstore.ErrConcurrency) {
		return problem.Conflict("concurrent_modification", "sheet was modified concurrently, retry")
	}
	if err != nil {
		return unavailable(err)
	}
	sh.Version = v
	return nil
}

// borrowerName decrypts a name sealed with the borrower key; erased borrowers get a pseudonym.
func (s *Service) borrowerName(ctx context.Context, b Borrower, sealed string) string {
	name, err := s.Keys.OpenString(ctx, b.Subject(), sealed)
	if err == nil && !b.Erased {
		return name
	}
	if err != nil && !errors.Is(err, cryptox.ErrShredded) {
		s.Log.WarnContext(ctx, "borrower name not readable", "subject_kind", b.Kind, "err", err)
	}
	if b.Kind == KindMember {
		return "Ancien membre #" + shortID(b.MemberID)
	}
	return person.Pseudonym(b.PersonID)
}

// View converts a state document, decrypting the borrower and signer names.
func (s *Service) View(ctx context.Context, sh Sheet) View {
	v := View{
		ID: sh.ID, Version: sh.Version, SiteID: sh.SiteID, ProjectID: sh.ProjectID,
		Borrower: BorrowerView{Kind: sh.Borrower.Kind, MemberID: sh.Borrower.MemberID, PersonID: sh.Borrower.PersonID,
			DisplayName: s.borrowerName(ctx, sh.Borrower, sh.Borrower.Name), Erased: sh.Borrower.Erased},
		Lines: sh.Lines, DueAt: sh.DueAt, Overdue: sh.Active() && s.now().After(sh.DueAt), Purpose: sh.Purpose,
		Status: sh.Status, CheckoutPhotoIDs: nonNil(sh.CheckoutPhotoIDs), Returns: sh.Returns, Reminders: sh.Reminders,
		CreatedBy: sh.CreatedBy, CreatedAt: sh.CreatedAt, UpdatedAt: sh.UpdatedAt, SubmittedAt: sh.SubmittedAt,
		ApprovedAt: sh.ApprovedAt, ApprovedBy: sh.ApprovedBy, ReturnedAt: sh.ReturnedAt, CancelledAt: sh.CancelledAt,
	}
	if v.Lines == nil {
		v.Lines = []Line{}
	}
	if v.Returns == nil {
		v.Returns = []Return{}
	}
	if sig := sh.Signature; sig != nil {
		v.Signature = &SignatureView{FileID: sig.FileID, CertificateFileID: sig.CertificateFileID,
			SignerName: s.borrowerName(ctx, sh.Borrower, sig.SignerName), SignedAt: sig.SignedAt}
	}
	if sh.Signing != nil && sh.Status == StatusSigning {
		v.Signing = &SigningView{RequestedAt: sh.Signing.RequestedAt}
	}
	return v
}

// items fetches and checks items for a sheet of site; failures are reported per field.
func (s *Service) items(ctx context.Context, site string, itemIDs []string) ([]Line, map[string]string, error) {
	lines := make([]Line, 0, len(itemIDs))
	fields := map[string]string{}
	for i, id := range itemIDs {
		key := fmt.Sprintf("item_ids.%d", i)
		it, err := s.Inventory.Item(ctx, id)
		switch {
		case errors.Is(err, clients.ErrNotFound), errors.Is(err, clients.ErrForbidden):
			fields[key] = "not_found"
			continue
		case err != nil:
			return nil, nil, err
		case it.SiteID != site:
			fields[key] = "site"
		case it.Status != clients.StatusAvailable:
			fields[key] = "unavailable"
		}
		lines = append(lines, Line{ItemID: id, Name: it.Name, ShortCode: it.ShortCode})
	}
	return lines, fields, nil
}

// busy returns the items held by another active sheet (inventory status may lag behind events).
func (s *Service) busy(ctx context.Context, sheetID string, itemIDs []string) (map[string]bool, error) {
	cur, err := mongox.Primary(s.Store.Sheets).Find(ctx, bson.D{
		{Key: "item_ids", Value: bson.D{{Key: "$in", Value: itemIDs}}},
		{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{StatusOngoing, StatusPartial}}}},
		{Key: "_id", Value: bson.D{{Key: "$ne", Value: sheetID}}},
	})
	if err != nil {
		return nil, unavailable(err)
	}
	var others []Sheet
	if err := cur.All(ctx, &others); err != nil {
		return nil, unavailable(err)
	}
	out := map[string]bool{}
	for _, o := range others {
		for _, id := range o.OpenItemIDs() {
			out[id] = true
		}
	}
	return out, nil
}

// checkItems validates items, returning lines or a problem built by mk.
func (s *Service) checkItems(ctx context.Context, sheetID, site string, itemIDs []string, mk func(map[string]string) error) ([]Line, error) {
	if len(itemIDs) == 0 {
		return []Line{}, nil
	}
	lines, fields, err := s.items(ctx, site, itemIDs)
	if err != nil {
		return nil, err
	}
	held, err := s.busy(ctx, sheetID, itemIDs)
	if err != nil {
		return nil, err
	}
	for i, id := range itemIDs {
		if key := fmt.Sprintf("item_ids.%d", i); held[id] && fields[key] == "" {
			fields[key] = "unavailable"
		}
	}
	if len(fields) > 0 {
		return nil, mk(fields)
	}
	return lines, nil
}

// checkFiles verifies that files belong to the sheet.
func (s *Service) checkFiles(ctx context.Context, sh Sheet, field string, fileIDs []string) error {
	owner := sh.ARN().String()
	fields := map[string]string{}
	for i, id := range fileIDs {
		f, err := s.Files.Get(ctx, id)
		switch {
		case errors.Is(err, clients.ErrNotFound), errors.Is(err, clients.ErrForbidden):
			fields[fmt.Sprintf("%s.%d", field, i)] = "not_found"
		case err != nil:
			return err
		case f.Owner != owner:
			fields[fmt.Sprintf("%s.%d", field, i)] = "owner"
		}
	}
	if len(fields) > 0 {
		return problem.Validation(fields)
	}
	return nil
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func lineIDs(lines []Line) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = l.ItemID
	}
	return out
}
