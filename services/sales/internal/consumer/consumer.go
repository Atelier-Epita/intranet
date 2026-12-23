// Package consumer applies the finance quote and invoice events, and the production events of the projects,
// to the orders they belong to.
package consumer

import (
	"context"
	"log/slog"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
)

// Group is the consumer group of the sales service.
const Group = "sales-finance"

// Topics consumed by sales.
var Topics = []string{"finance.quote.v1", "finance.invoice.v1", "projects.production.v1"}

const productionUpdated = "projects.production.updated"

// Handler applies events to orders. Malformed events and those without order are skipped; store errors are retried by the consumer.
func Handler(orders *order.Service, log *slog.Logger) kafkax.EventFunc {
	return func(ctx context.Context, ev cloudevent.Event) error {
		if ev.Type == productionUpdated {
			var e order.ProductionEvent
			if err := ev.Decode(&e); err != nil {
				log.WarnContext(ctx, "dropping malformed production event", "event", ev.ID)
				return nil
			}
			e.At = ev.Time
			return orders.SyncProduction(ctx, e)
		}
		quote := strings.HasPrefix(ev.Type, "finance.quote.")
		if !quote && !strings.HasPrefix(ev.Type, "finance.invoice.") {
			return nil
		}
		var e order.FinanceEvent
		if err := ev.Decode(&e); err != nil {
			log.WarnContext(ctx, "dropping malformed finance event", "event", ev.ID)
			return nil
		}
		e.Type = ev.Type
		if quote {
			// A quote event is about the quote, even when it names the invoice made from it.
			e.InvoiceID = ""
		}
		return orders.Sync(ctx, e)
	}
}
