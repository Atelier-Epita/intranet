package payment

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
)

// Consumer group and event type of the bank-sync transactions.
const (
	Group           = "finance-bank"
	EventImported   = "bank.transaction.imported"
	maxRemittance   = 1000
	maxCounterparty = 200
)

// importedData is the payload of bank.transaction.imported; unknown fields are ignored.
type importedData struct {
	TransactionID string `json:"transaction_id"`
	AccountID     string `json:"account_id"`
	SiteID        string `json:"site_id"`
	AmountCents   int64  `json:"amount_cents"`
	Currency      string `json:"currency"`
	BookingDate   string `json:"booking_date"`
	Counterparty  string `json:"counterparty"`
	Remittance    string `json:"remittance"`
}

func truncate(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// Handler ingests imported bank transactions (idempotent). Malformed events are skipped; store
// errors are retried by the consumer.
func Handler(s *Service, log *slog.Logger) func(context.Context, *kgo.Record) error {
	return func(ctx context.Context, rec *kgo.Record) error {
		var ev cloudevent.Event
		if err := json.Unmarshal(rec.Value, &ev); err != nil {
			log.WarnContext(ctx, "dropping malformed event", "topic", rec.Topic, "offset", rec.Offset)
			return nil
		}
		if ev.Type != EventImported {
			return nil
		}
		var d importedData
		if err := ev.Decode(&d); err != nil || d.TransactionID == "" || len(d.TransactionID) > 128 ||
			!access.ValidSite(d.SiteID) || !invoice.ValidDate(d.BookingDate) {
			log.WarnContext(ctx, "dropping malformed bank transaction", "event", ev.ID)
			return nil
		}
		ctx = principal.WithContext(ev.Context(ctx), principal.Principal{ID: "finance", Kind: principal.KindService, RequestID: ev.ID})
		return s.Ingest(ctx, Transaction{ID: d.TransactionID, AccountID: d.AccountID, SiteID: d.SiteID, AmountCents: d.AmountCents,
			Currency: d.Currency, BookingDate: d.BookingDate, Counterparty: truncate(d.Counterparty, maxCounterparty),
			Remittance: truncate(d.Remittance, maxRemittance)})
	}
}
