package item

import (
	"context"
	"errors"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
)

// CheckOut marks an item as borrowed by a sheet. It is idempotent: an item already held by
// the sheet is left unchanged. Unknown or deleted items are ignored.
func (s *Service) CheckOut(ctx context.Context, id, sheetID string) error {
	return s.custody(ctx, id, func(it *Item) *StatusChangedData {
		if it.Custody != nil && it.Custody.SheetID == sheetID {
			return nil
		}
		d := &StatusChangedData{From: it.Status, To: StatusBorrowed, SheetID: sheetID, Reason: "checkout"}
		it.Status, it.Custody, it.UseCount = StatusBorrowed, &Custody{SheetID: sheetID, Since: s.now()}, it.UseCount+1
		now := s.now()
		it.LastUsedAt = &now
		return d
	})
}

// Return marks an item returned by a sheet as available. Items held by another sheet, or not
// borrowed anymore, are left unchanged (idempotent).
func (s *Service) Return(ctx context.Context, id, sheetID string) error {
	return s.custody(ctx, id, func(it *Item) *StatusChangedData {
		if it.Status != StatusBorrowed || it.Custody != nil && it.Custody.SheetID != sheetID {
			return nil
		}
		d := &StatusChangedData{From: it.Status, To: StatusAvailable, SheetID: sheetID, Reason: "return"}
		it.Status, it.Custody = StatusAvailable, nil
		now := s.now()
		it.LastUsedAt = &now
		return d
	})
}

func (s *Service) custody(ctx context.Context, id string, change func(*Item) *StatusChangedData) error {
	return retry(func() error {
		it, err := s.loadLive(ctx, id)
		if errors.Is(err, errNotFound) || errors.Is(err, errDeleted) {
			s.Log.WarnContext(ctx, "custody event for unknown item", "item", id)
			return nil
		}
		if err != nil {
			return err
		}
		expected := it.Version
		d := change(&it)
		if d == nil {
			return nil
		}
		return s.save(ctx, &it, expected, "custody", eventstore.Change{Type: EventStatusChanged, Data: *d})
	})
}
