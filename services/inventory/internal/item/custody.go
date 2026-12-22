package item

import (
	"context"
	"errors"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
)

// CheckOut marks an item as borrowed by a sheet. It is idempotent: an item already held by
// the sheet is left unchanged. Unknown or deleted items are ignored.
func (s *Service) CheckOut(ctx context.Context, id, sheetID string) error {
	return s.custody(ctx, id, sheetID, "checkout", func(it *Item) bool {
		if it.Custody != nil && it.Custody.SheetID == sheetID {
			return false
		}
		it.Status, it.Custody, it.UseCount = StatusBorrowed, &Custody{SheetID: sheetID, Since: s.Clock.Now()}, it.UseCount+1
		return true
	})
}

// Return marks an item returned by a sheet as available. Items held by another sheet, or not
// borrowed anymore, are left unchanged (idempotent).
func (s *Service) Return(ctx context.Context, id, sheetID string) error {
	return s.custody(ctx, id, sheetID, "return", func(it *Item) bool {
		if it.Status != StatusBorrowed || it.Custody != nil && it.Custody.SheetID != sheetID {
			return false
		}
		it.Status, it.Custody = StatusAvailable, nil
		return true
	})
}

// custody saves the item when change reports that it modified it.
func (s *Service) custody(ctx context.Context, id, sheetID, reason string, change func(*Item) bool) error {
	_, err := retry(func() (Item, error) {
		it, err := s.loadLive(ctx, id)
		if errors.Is(err, errNotFound) || errors.Is(err, errDeleted) {
			s.Log.WarnContext(ctx, "custody event for unknown item", "item", id)
			return it, nil
		}
		from := it.Status
		if err != nil || !change(&it) {
			return it, err
		}
		now := s.Clock.Now()
		it.LastUsedAt = &now
		data := StatusChangedData{From: from, To: it.Status, SheetID: sheetID, Reason: reason}
		err = s.save(ctx, &it, "custody", eventstore.Change{Type: EventStatusChanged, Data: data})
		return it, err
	})
	return err
}
