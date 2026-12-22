// Package purchases adds the consumables received through finance purchases to the stock
// (finance.purchase.received), once per purchase line and receipt.
package purchases

import (
	"context"
	"log/slog"
	"strconv"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
)

// Group is the consumer group.
const Group = "inventory-purchases"

// EventReceived is the event type consumed from finance.purchase.v1.
const EventReceived = "finance.purchase.received"

const maxLines = 200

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
	ProjectID  string `json:"project_id"`
	// ReceiptSeq numbers partial receipts (absent in legacy events: 0).
	ReceiptSeq int    `json:"receipt_seq"`
	Lines      []line `json:"lines"`
}

// Handler applies received purchases. Malformed events and unknown items are skipped; store
// errors are retried by the consumer (receipts are idempotent per purchase line and receipt).
func Handler(items *item.Service, log *slog.Logger) kafkax.EventFunc {
	return func(ctx context.Context, ev cloudevent.Event) error {
		if ev.Type != EventReceived {
			return nil
		}
		var d receivedData
		if err := ev.Decode(&d); err != nil || !ids.Valid(d.PurchaseID) || len(d.Lines) > maxLines || d.ReceiptSeq < 0 {
			log.WarnContext(ctx, "dropping malformed purchase event", "event", ev.ID)
			return nil
		}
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
