package sheet

import (
	"context"
	"slices"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Return records returned items (partial returns allowed); the sheet is returned once every
// item is back, which starts the identity retention of an external borrower.
func (s *Service) Return(ctx context.Context, id string, in ReturnInput) (Sheet, error) {
	sh, err := s.Load(ctx, id)
	if err != nil {
		return sh, err
	}
	if !sh.Active() {
		return sh, problem.Conflict("sheet_not_active", "only checked out sheets accept returns")
	}
	if err := in.Validate(sh); err != nil {
		return sh, err
	}
	in.PhotoIDs = nonNil(in.PhotoIDs)
	if err := s.checkFiles(ctx, sh, "photo_ids", in.PhotoIDs); err != nil {
		return sh, err
	}
	now := s.Now.Now()
	r := Return{ID: ids.New(), ItemIDs: in.ItemIDs, PhotoIDs: in.PhotoIDs, ConditionNote: strings.TrimSpace(in.ConditionNote),
		ReturnedBy: principal.FromContext(ctx).ID, At: now}
	for i := range sh.Lines {
		if slices.Contains(in.ItemIDs, sh.Lines[i].ItemID) {
			sh.Lines[i].ReturnedAt, sh.Lines[i].ReturnID = &now, r.ID
		}
	}
	sh.Returns = append(sh.Returns, r)
	changes := []eventstore.Change{{Type: EventItemsReturned, Data: ItemsReturnedData{SheetID: sh.ID, ItemIDs: in.ItemIDs}}}
	sh.Status = StatusPartial
	if len(sh.OpenItemIDs()) == 0 {
		sh.Status, sh.ReturnedAt = StatusReturned, &now
		changes = append(changes, eventstore.Change{Type: EventReturned, Data: ResolvedData{SheetID: sh.ID, SiteID: sh.SiteID}})
	}
	if err := s.save(ctx, &sh, sh.Version, "return", changes...); err != nil {
		return sh, err
	}
	if sh.Status == StatusReturned {
		s.settle(ctx, sh)
	}
	return sh, nil
}
