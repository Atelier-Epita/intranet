// Package purchases adds the consumables received through finance purchases to the stock
// (finance.purchase.received), once per purchase line and receipt.
package purchases

import (
	"context"
	"encoding/json"
	"log/slog"
	"strconv"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
)

// Consumer group, topic and event type.
const (
	Group         = "inventory-purchases"
	Topic         = "finance.purchase.v1"
	EventReceived = "finance.purchase.received"
	MaxLines      = 200
)

// Items is the part of the item service the consumer needs.
type Items interface {
	Receive(ctx context.Context, id string, r item.Receipt) (bool, error)
}

// line is a received line; unknown fields are ignored. Quantity is in item units
// (quantity_milli, when present, takes precedence to avoid float rounding).
type line struct {
	LineID        string   `json:"line_id"`
	ItemID        string   `json:"item_id"`
	Quantity      float64  `json:"quantity"`
	QuantityMilli *int64   `json:"quantity_milli"`
	UnitCostCents *float64 `json:"unit_cost_cents"`
}

type receivedData struct {
	PurchaseID string `json:"purchase_id"`
	SiteID     string `json:"site_id"`
	ProjectID  string `json:"project_id"`
	// ReceiptSeq numbers partial receipts (absent in legacy events: 0).
	ReceiptSeq int    `json:"receipt_seq"`
	Lines      []line `json:"lines"`
}

// Handler applies received purchases. Malformed events and unknown items are skipped; store
// errors are retried by the consumer (receipts are idempotent per purchase line and receipt).
func Handler(items Items, log *slog.Logger) func(context.Context, *kgo.Record) error {
	return func(ctx context.Context, rec *kgo.Record) error {
		var ev cloudevent.Event
		if err := json.Unmarshal(rec.Value, &ev); err != nil {
			log.WarnContext(ctx, "dropping malformed event", "topic", rec.Topic, "offset", rec.Offset)
			return nil
		}
		if ev.Type != EventReceived {
			return nil
		}
		var d receivedData
		if err := ev.Decode(&d); err != nil || !ids.Valid(d.PurchaseID) || len(d.Lines) > MaxLines || d.ReceiptSeq < 0 {
			log.WarnContext(ctx, "dropping malformed purchase event", "event", ev.ID)
			return nil
		}
		ctx = principal.WithContext(ev.Context(ctx), principal.Principal{ID: "inventory", Kind: principal.KindService, RequestID: ev.ID})
		for i, l := range d.Lines {
			if !ids.Valid(l.ItemID) {
				continue
			}
			r := item.Receipt{PurchaseID: d.PurchaseID, LineID: l.LineID, ProjectID: d.ProjectID, Quantity: l.Quantity, Seq: d.ReceiptSeq}
			if r.LineID == "" {
				r.LineID = strconv.Itoa(i + 1)
			}
			if l.QuantityMilli != nil {
				r.Quantity = float64(*l.QuantityMilli) / 1000
			}
			if l.UnitCostCents != nil {
				cost := *l.UnitCostCents / 100
				r.UnitCost = &cost
			}
			applied, err := items.Receive(ctx, l.ItemID, r)
			if err != nil {
				return err
			}
			if !applied {
				log.InfoContext(ctx, "purchase line not applied", "purchase", d.PurchaseID, "item", l.ItemID)
			}
		}
		return nil
	}
}
