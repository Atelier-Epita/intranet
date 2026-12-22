// Package custody applies borrowing sheet events to item statuses (inventory owns item status).
package custody

import (
	"context"
	"log/slog"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
)

// Group is the consumer group.
const Group = "inventory-custody"

// Event types consumed from borrowing.sheet.v1.
const (
	EventCheckedOut    = "borrowing.sheet.checked_out"
	EventItemsReturned = "borrowing.sheet.items_returned"
)

const maxItems = 500

// Handler applies checkout and return events. Malformed or unknown events are skipped;
// store errors are retried by the consumer.
func Handler(items *item.Service, log *slog.Logger) kafkax.EventFunc {
	return func(ctx context.Context, ev cloudevent.Event) error {
		apply := items.CheckOut
		switch ev.Type {
		case EventCheckedOut:
		case EventItemsReturned:
			apply = items.Return
		default:
			return nil
		}
		var d struct {
			SheetID string   `json:"sheet_id"`
			ItemIDs []string `json:"item_ids"`
		}
		if err := ev.Decode(&d); err != nil || d.SheetID == "" || len(d.ItemIDs) > maxItems {
			log.WarnContext(ctx, "dropping malformed sheet event", "event", ev.ID)
			return nil
		}
		for _, id := range d.ItemIDs {
			if err := apply(ctx, id, d.SheetID); err != nil {
				return err
			}
		}
		return nil
	}
}
