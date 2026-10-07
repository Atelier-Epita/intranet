// Package custody applies borrowing sheet events to item statuses (inventory owns item status).
package custody

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

// Event types consumed from borrowing.sheet.v1.
const (
	EventCheckedOut    = "borrowing.sheet.checked_out"
	EventItemsReturned = "borrowing.sheet.items_returned"
)

// MaxItems bounds the items handled per event.
const MaxItems = 500

// Items is the part of the item service custody needs.
type Items interface {
	CheckOut(ctx context.Context, id, sheetID string) error
	Return(ctx context.Context, id, sheetID string) error
}

// sheetData is the payload subset read from borrowing events; unknown fields are ignored.
type sheetData struct {
	SheetID string   `json:"sheet_id"`
	SiteID  string   `json:"site_id"`
	ItemIDs []string `json:"item_ids"`
}

// Handler applies checkout and return events. Malformed or unknown events are skipped;
// store errors are retried by the consumer.
func Handler(items Items, log *slog.Logger) func(context.Context, *kgo.Record) error {
	return func(ctx context.Context, rec *kgo.Record) error {
		var ev cloudevent.Event
		if err := json.Unmarshal(rec.Value, &ev); err != nil {
			log.WarnContext(ctx, "dropping malformed event", "topic", rec.Topic, "offset", rec.Offset)
			return nil
		}
		apply := items.CheckOut
		switch ev.Type {
		case EventCheckedOut:
		case EventItemsReturned:
			apply = items.Return
		default:
			return nil
		}
		var d sheetData
		if err := ev.Decode(&d); err != nil || d.SheetID == "" || len(d.ItemIDs) > MaxItems {
			log.WarnContext(ctx, "dropping malformed sheet event", "event", ev.ID)
			return nil
		}
		ctx = principal.WithContext(ev.Context(ctx), principal.Principal{ID: "inventory", Kind: principal.KindService, RequestID: ev.ID})
		for _, id := range d.ItemIDs {
			if err := apply(ctx, id, d.SheetID); err != nil {
				return err
			}
		}
		return nil
	}
}
