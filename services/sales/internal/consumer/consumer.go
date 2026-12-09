// Package consumer applies the finance quote and invoice events to the orders they belong to.
package consumer

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// Group is the consumer group of the sales service.
const Group = "sales-finance"

// Topics consumed by sales.
var Topics = []string{"finance.quote.v1", "finance.invoice.v1"}

// Syncer applies finance events.
type Syncer interface {
	Sync(ctx context.Context, e order.FinanceEvent) error
}

type data struct {
	QuoteID    string `json:"quote_id"`
	InvoiceID  string `json:"invoice_id"`
	OrderID    string `json:"order_id"`
	Kind       string `json:"kind"`
	Status     string `json:"status"`
	Number     string `json:"number"`
	CreditedID string `json:"credited_id"`
	GrossCents int64  `json:"gross_cents"`
	PaidCents  int64  `json:"paid_cents"`
}

// Handler dispatches records to s. Malformed events and documents without order are skipped;
// store errors are retried by the consumer.
func Handler(s Syncer, log *slog.Logger) func(context.Context, *kgo.Record) error {
	return func(ctx context.Context, rec *kgo.Record) error {
		var ev cloudevent.Event
		if err := json.Unmarshal(rec.Value, &ev); err != nil {
			log.WarnContext(ctx, "dropping malformed event", "topic", rec.Topic, "offset", rec.Offset)
			return nil
		}
		if !strings.HasPrefix(ev.Type, "finance.quote.") && !strings.HasPrefix(ev.Type, "finance.invoice.") {
			return nil
		}
		var d data
		if err := ev.Decode(&d); err != nil {
			log.WarnContext(ctx, "dropping malformed finance event", "event", ev.ID)
			return nil
		}
		if d.OrderID == "" {
			return nil
		}
		if strings.HasPrefix(ev.Type, "finance.quote.") {
			d.InvoiceID = ""
		}
		ctx = principal.WithContext(ev.Context(ctx), principal.Principal{ID: store.Service, Kind: principal.KindService, RequestID: ev.ID})
		return s.Sync(ctx, order.FinanceEvent{Type: ev.Type, OrderID: d.OrderID, QuoteID: d.QuoteID, InvoiceID: d.InvoiceID,
			Kind: d.Kind, Status: d.Status, Number: d.Number, CreditedID: d.CreditedID, GrossCents: d.GrossCents, PaidCents: d.PaidCents})
	}
}
