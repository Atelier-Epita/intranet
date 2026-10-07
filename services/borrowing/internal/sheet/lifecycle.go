package sheet

import (
	"context"
	"errors"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/person"
)

func validation(f map[string]string) error { return problem.Validation(f) }

func unavailableItems(f map[string]string) error {
	p := problem.Conflict("items_unavailable", "some items cannot be borrowed any more")
	p.Fields = f
	return p
}

func keyringDown(err error) error { return problem.Unavailable("keyring unavailable").Wrap(err) }

func wrongStatus(code, detail string) error { return problem.Conflict(code, detail) }

// Create stores a draft sheet, possibly without items. Items must be available on the sheet site.
func (s *Service) Create(ctx context.Context, in Input) (Sheet, error) {
	now := s.now()
	in.Borrower.DisplayName = strings.TrimSpace(in.Borrower.DisplayName)
	if err := in.Validate(now); err != nil {
		return Sheet{}, err
	}
	id := ids.New()
	lines, err := s.checkItems(ctx, id, in.SiteID, in.ItemIDs, validation)
	if err != nil {
		return Sheet{}, err
	}
	b := Borrower{Kind: in.Borrower.Kind, MemberID: in.Borrower.MemberID, PersonID: in.Borrower.PersonID}
	name := in.Borrower.DisplayName
	if b.Kind == KindExternal {
		p, err := s.Persons.Hold(ctx, b.PersonID, in.SiteID)
		if problem.From(err).Code == "person_not_found" {
			return Sheet{}, validation(map[string]string{"borrower.person_id": "not_found"})
		}
		if err != nil {
			return Sheet{}, err
		}
		name = s.Persons.DisplayName(ctx, p)
	}
	if b.Name, err = s.Keys.SealString(ctx, b.Subject(), name); err != nil {
		return Sheet{}, keyringDown(err)
	}
	sh := Sheet{
		ID: id, SiteID: in.SiteID, ProjectID: in.ProjectID, Borrower: b, Lines: lines, ItemIDs: lineIDs(lines),
		DueAt: in.DueAt.UTC(), Purpose: strings.TrimSpace(in.Purpose), Status: StatusDraft,
		SearchTerms: s.Index.Terms(name), CreatedBy: principal.FromContext(ctx).ID, CreatedAt: now,
	}
	data := CreatedData{SheetID: id, SiteID: sh.SiteID, ProjectID: sh.ProjectID, BorrowerKind: b.Kind,
		MemberID: b.MemberID, PersonID: b.PersonID, ItemIDs: sh.ItemIDs, DueAt: sh.DueAt}
	if err := s.save(ctx, &sh, 0, "create", eventstore.Change{Type: EventCreated, Data: data}); err != nil {
		s.settle(ctx, sh)
		return Sheet{}, err
	}
	return sh, nil
}

// Update edits a draft.
func (s *Service) Update(ctx context.Context, id string, p Patch) (Sheet, error) {
	if err := p.Validate(s.now()); err != nil {
		return Sheet{}, err
	}
	sh, err := s.Load(ctx, id)
	if err != nil {
		return sh, err
	}
	if sh.Status != StatusDraft {
		return sh, wrongStatus("sheet_not_editable", "only drafts can be edited")
	}
	expected := sh.Version
	var fields []string
	if p.ItemIDs != nil {
		lines, err := s.checkItems(ctx, sh.ID, sh.SiteID, *p.ItemIDs, validation)
		if err != nil {
			return sh, err
		}
		sh.Lines, sh.ItemIDs, fields = lines, lineIDs(lines), append(fields, "item_ids")
	}
	if p.CheckoutPhotoIDs != nil {
		if err := s.checkFiles(ctx, sh, "checkout_photo_ids", *p.CheckoutPhotoIDs); err != nil {
			return sh, err
		}
		sh.CheckoutPhotoIDs, fields = *p.CheckoutPhotoIDs, append(fields, "checkout_photo_ids")
	}
	if p.DueAt != nil {
		sh.DueAt, fields = p.DueAt.UTC(), append(fields, "due_at")
	}
	if p.Purpose != nil {
		sh.Purpose, fields = strings.TrimSpace(*p.Purpose), append(fields, "purpose")
	}
	if len(fields) == 0 {
		return sh, nil
	}
	return sh, s.save(ctx, &sh, expected, "update", eventstore.Change{Type: EventUpdated, Data: UpdatedData{SheetID: sh.ID, Fields: fields}})
}

// Submit signs a draft and sends it for approval. The draft needs at least one item and
// external borrowers an ID photo.
func (s *Service) Submit(ctx context.Context, id string, in SubmitInput) (Sheet, error) {
	if err := in.Validate(); err != nil {
		return Sheet{}, err
	}
	sh, err := s.Load(ctx, id)
	if err != nil {
		return sh, err
	}
	switch {
	case sh.Status != StatusDraft:
		return sh, wrongStatus("sheet_not_draft", "only drafts can be submitted")
	case len(sh.ItemIDs) == 0:
		return sh, validation(map[string]string{"item_ids": "required"})
	case !sh.DueAt.After(s.now()):
		return sh, validation(map[string]string{"due_at": "future"})
	}
	if sh.Borrower.Kind == KindExternal {
		p, err := s.Persons.Load(ctx, sh.Borrower.PersonID)
		if err != nil {
			return sh, err
		}
		if p.PhotoKey == "" || p.Status != person.StatusActive {
			return sh, wrongStatus("identity_photo_required", "an identity document photo is required")
		}
	}
	if err := s.checkFiles(ctx, sh, "signature_file_id", []string{in.SignatureFileID}); err != nil {
		return sh, err
	}
	signer, err := s.Keys.SealString(ctx, sh.Borrower.Subject(), strings.TrimSpace(in.SignerName))
	if err != nil {
		return sh, keyringDown(err)
	}
	now, expected := s.now(), sh.Version
	sh.Signature = &Signature{FileID: in.SignatureFileID, SignerName: signer, SignedAt: now}
	sh.Status, sh.SubmittedAt = StatusPending, &now
	data := SubmittedData{SheetID: sh.ID, SignatureFileID: in.SignatureFileID, SignedAt: now}
	return sh, s.save(ctx, &sh, expected, "submit", eventstore.Change{Type: EventSubmitted, Data: data})
}

// Approve checks the items out: they must still be available.
func (s *Service) Approve(ctx context.Context, id string) (Sheet, error) {
	sh, err := s.Load(ctx, id)
	if err != nil {
		return sh, err
	}
	switch {
	case sh.Status != StatusPending:
		return sh, wrongStatus("sheet_not_pending", "only submitted sheets can be approved")
	case !sh.DueAt.After(s.now()):
		return sh, validation(map[string]string{"due_at": "future"})
	}
	if _, err := s.checkItems(ctx, sh.ID, sh.SiteID, sh.ItemIDs, unavailableItems); err != nil {
		return sh, err
	}
	p := principal.FromContext(ctx)
	now, expected := s.now(), sh.Version
	sh.Status, sh.ApprovedAt, sh.ApprovedBy = StatusOngoing, &now, p.ID
	return sh, s.save(ctx, &sh, expected, "approve",
		eventstore.Change{Type: EventApproved, Data: ApprovedData{SheetID: sh.ID, ApprovedBy: p.ID}},
		eventstore.Change{Type: EventCheckedOut, Data: CheckedOutData{SheetID: sh.ID, SiteID: sh.SiteID, ItemIDs: sh.ItemIDs}})
}

// Cancel abandons a sheet before checkout.
func (s *Service) Cancel(ctx context.Context, id string) (Sheet, error) {
	sh, err := s.Load(ctx, id)
	if err != nil {
		return sh, err
	}
	if sh.Status != StatusDraft && sh.Status != StatusPending {
		return sh, wrongStatus("sheet_not_cancellable", "only sheets not checked out can be cancelled")
	}
	return s.cancel(ctx, sh)
}

func (s *Service) cancel(ctx context.Context, sh Sheet) (Sheet, error) {
	now, expected := s.now(), sh.Version
	sh.Status, sh.CancelledAt = StatusCancelled, &now
	err := s.save(ctx, &sh, expected, "cancel", eventstore.Change{Type: EventCancelled, Data: ResolvedData{SheetID: sh.ID, SiteID: sh.SiteID}})
	if err == nil {
		s.settle(ctx, sh)
	}
	return sh, err
}

// settle starts the identity retention of an external borrower; failures are retried by the job.
func (s *Service) settle(ctx context.Context, sh Sheet) {
	if sh.Borrower.Kind != KindExternal {
		return
	}
	if err := s.Persons.Settle(ctx, sh.Borrower.PersonID); err != nil && !errors.Is(err, context.Canceled) {
		s.Log.WarnContext(ctx, "person retention not started", "person", sh.Borrower.PersonID, "err", err)
	}
}
