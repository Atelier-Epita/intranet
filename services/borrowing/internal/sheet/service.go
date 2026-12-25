package sheet

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/blindindex"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/person"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/store"
)

// Service handles sheet commands and queries.
type Service struct {
	Store     *store.Store
	Keys      *cryptox.Keyring
	Persons   *person.Service
	Inventory *clients.Inventory
	Members   *clients.Members
	Files     *svcclient.Files
	// Signed deletes the signed copies, SignedYears after the end of the loan.
	Signed      *clients.SignedFiles
	SignedYears int
	Vision      *clients.Vision
	Signatures  *signing.Client
	// SignedRedirect is where Documenso sends the signer after signing ({id} = sheet ID); empty
	// keeps Documenso's own page.
	SignedRedirect string
	Index          *blindindex.Index
	Log            *slog.Logger
	Now            clock.Func
}

var errNotFound = problem.NotFound("sheet_not_found", "sheet not found")

func unavailable(err error) error { return problem.Unavailable("sheet store unavailable").Wrap(err) }

// Load returns the sheet state or a not found problem.
func (s *Service) Load(ctx context.Context, id string) (Sheet, error) {
	if !ids.Valid(id) {
		return Sheet{}, errNotFound
	}
	sh, found, err := mongox.Get[Sheet](ctx, s.Store.Sheets, mongox.ByID(id))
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
	sh.UpdatedAt = s.Now.Now()
	sh.ItemIDs, sh.CheckoutPhotoIDs, sh.SearchTerms = nonNil(sh.ItemIDs), nonNil(sh.CheckoutPhotoIDs), nonNil(sh.SearchTerms)
	sh.Returns = nonNil(sh.Returns)
	rec := s.Store.Record(ctx, "borrowing.sheet."+action, sh.ARN().String())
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

// nameField names the name of a borrower in the keyring; the signature holds a copy of it.
const nameField = "name"

// borrowerName decrypts a name sealed with the borrower key; erased borrowers get a pseudonym.
func (s *Service) borrowerName(ctx context.Context, b Borrower, sealed string) string {
	name, err := s.Keys.OpenField(ctx, b.Subject(), nameField, sealed)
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
		Lines: nonNil(sh.Lines), DueAt: sh.DueAt, Overdue: sh.Active() && s.Now.Now().After(sh.DueAt), Purpose: sh.Purpose,
		Status: sh.Status, CheckoutPhotoIDs: nonNil(sh.CheckoutPhotoIDs), Returns: nonNil(sh.Returns), Reminders: sh.Reminders,
		CreatedBy: sh.CreatedBy, CreatedAt: sh.CreatedAt, UpdatedAt: sh.UpdatedAt, SubmittedAt: sh.SubmittedAt,
		ApprovedAt: sh.ApprovedAt, ApprovedBy: sh.ApprovedBy, ReturnedAt: sh.ReturnedAt, CancelledAt: sh.CancelledAt,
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
		case errors.Is(err, svcclient.ErrNotFound), errors.Is(err, svcclient.ErrForbidden):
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

func (s *Service) find(ctx context.Context, filter bson.D, opts ...options.Lister[options.FindOptions]) ([]Sheet, error) {
	shs, err := mongox.Find[Sheet](ctx, mongox.Primary(s.Store.Sheets), filter, opts...)
	if err != nil {
		return nil, unavailable(err)
	}
	return shs, nil
}

// markHeld reports in fields the items held by another active sheet (inventory status may lag
// behind events).
func (s *Service) markHeld(ctx context.Context, sheetID string, itemIDs []string, fields map[string]string) error {
	others, err := s.find(ctx, bson.D{activeStatus, {Key: "item_ids", Value: bson.D{{Key: "$in", Value: itemIDs}}},
		{Key: "_id", Value: bson.D{{Key: "$ne", Value: sheetID}}}})
	if err != nil {
		return err
	}
	for _, o := range others {
		for _, id := range o.OpenItemIDs() {
			key := fmt.Sprintf("item_ids.%d", slices.Index(itemIDs, id))
			if slices.Contains(itemIDs, id) && fields[key] == "" {
				fields[key] = "unavailable"
			}
		}
	}
	return nil
}

// checkItems returns the lines of itemIDs, which must be available on site.
func (s *Service) checkItems(ctx context.Context, sheetID, site string, itemIDs []string) (lines []Line, fields map[string]string, err error) {
	if lines, fields, err = s.items(ctx, site, itemIDs); err != nil || len(itemIDs) == 0 {
		return lines, fields, err
	}
	return lines, fields, s.markHeld(ctx, sheetID, itemIDs, fields)
}

// checkFiles verifies that files belong to the sheet.
func (s *Service) checkFiles(ctx context.Context, sh Sheet, field string, fileIDs []string) error {
	owner := sh.ARN().String()
	fields := map[string]string{}
	for i, id := range fileIDs {
		got, err := s.Files.Owner(ctx, id)
		switch {
		case errors.Is(err, svcclient.ErrNotFound), errors.Is(err, svcclient.ErrForbidden):
			fields[fmt.Sprintf("%s.%d", field, i)] = "not_found"
		case err != nil:
			return err
		case got != owner:
			fields[fmt.Sprintf("%s.%d", field, i)] = "owner"
		}
	}
	return problem.Invalid(fields)
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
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
