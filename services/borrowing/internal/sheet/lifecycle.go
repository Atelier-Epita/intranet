package sheet

import (
	"context"
	"errors"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

func keyringDown(err error) error { return problem.Unavailable("keyring unavailable").Wrap(err) }

// Create stores a draft sheet, possibly without items. Items must be available on the sheet site.
func (s *Service) Create(ctx context.Context, in Input) (Sheet, error) {
	now := s.Now.Now()
	in.Borrower.DisplayName = strings.TrimSpace(in.Borrower.DisplayName)
	if err := in.Validate(now); err != nil {
		return Sheet{}, err
	}
	id := ids.New()
	lines, fields, err := s.checkItems(ctx, id, in.SiteID, in.ItemIDs)
	if err != nil {
		return Sheet{}, err
	}
	if len(fields) > 0 {
		return Sheet{}, problem.Validation(fields)
	}
	b := Borrower{Kind: in.Borrower.Kind, MemberID: in.Borrower.MemberID, PersonID: in.Borrower.PersonID}
	name := in.Borrower.DisplayName
	if b.Kind == KindExternal {
		p, err := s.Persons.Hold(ctx, b.PersonID, in.SiteID)
		if problem.From(err).Code == "person_not_found" {
			return Sheet{}, problem.Validation(map[string]string{"borrower.person_id": "not_found"})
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
	if err := p.Validate(s.Now.Now()); err != nil {
		return Sheet{}, err
	}
	sh, err := s.Load(ctx, id)
	if err != nil {
		return sh, err
	}
	if sh.Status != StatusDraft {
		return sh, problem.Conflict("sheet_not_editable", "only drafts can be edited")
	}
	var fields []string
	if p.ItemIDs != nil {
		lines, bad, err := s.checkItems(ctx, sh.ID, sh.SiteID, *p.ItemIDs)
		if err != nil {
			return sh, err
		}
		if len(bad) > 0 {
			return sh, problem.Validation(bad)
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
	return sh, s.save(ctx, &sh, sh.Version, "update", eventstore.Change{Type: EventUpdated, Data: UpdatedData{SheetID: sh.ID, Fields: fields}})
}

// Cancel abandons a sheet before checkout.
func (s *Service) Cancel(ctx context.Context, id string) (Sheet, error) {
	sh, err := s.Load(ctx, id)
	if err != nil {
		return sh, err
	}
	if !sh.Open() {
		return sh, problem.Conflict("sheet_not_cancellable", "only sheets not checked out can be cancelled")
	}
	return s.cancel(ctx, sh)
}

func (s *Service) cancel(ctx context.Context, sh Sheet) (Sheet, error) {
	now, signing := s.Now.Now(), sh.Signing
	sh.Status, sh.CancelledAt, sh.Signing = StatusCancelled, &now, nil
	err := s.save(ctx, &sh, sh.Version, "cancel", eventstore.Change{Type: EventCancelled, Data: ResolvedData{SheetID: sh.ID, SiteID: sh.SiteID}})
	if err == nil {
		if signing != nil {
			s.dropEnvelope(ctx, signing.EnvelopeID)
		}
		s.settle(ctx, sh)
	}
	return sh, err
}

// settle starts the identity retention of an external borrower; failures are retried by the job.
func (s *Service) settle(ctx context.Context, sh Sheet) {
	if sh.Borrower.Kind != KindExternal {
		return
	}
	if _, err := s.Persons.Settle(ctx, sh.Borrower.PersonID); err != nil && !errors.Is(err, context.Canceled) {
		s.Log.WarnContext(ctx, "person retention not started", "person", sh.Borrower.PersonID, "err", err)
	}
}
