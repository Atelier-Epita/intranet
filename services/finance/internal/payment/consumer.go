package payment

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/services/finance/internal/valid"
)

// Consumer group and event type of the bank-sync transactions.
const (
	Group           = "finance-bank"
	EventImported   = "bank.transaction.imported"
	maxRemittance   = 1000
	maxCounterparty = 200
)

// importedData is the payload of bank.transaction.imported; unknown fields are ignored. Texts holds the
// counterparty and the remittance, wrapped by the shared KEK ("<KEK ID>:<base64>"); events of older versions have them in clear.
type importedData struct {
	TransactionID string `json:"transaction_id"`
	AccountID     string `json:"account_id"`
	SiteID        string `json:"site_id"`
	AmountCents   int64  `json:"amount_cents"`
	Currency      string `json:"currency"`
	BookingDate   string `json:"booking_date"`
	Texts         string `json:"texts"`
	Counterparty  string `json:"counterparty"`
	Remittance    string `json:"remittance"`
}

// openEvent sets the clear texts of d. Errors are not final: a wrong KEK must not lose transactions.
func (s *Service) openEvent(d *importedData) error {
	if d.Texts == "" {
		return nil
	}
	id, b64, _ := strings.Cut(d.Texts, ":")
	sealed, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return fmt.Errorf("payment: event texts: %w", err)
	}
	raw, err := s.KEK.UnwrapWith(id, sealed)
	if err != nil {
		return fmt.Errorf("payment: event texts: %w", err)
	}
	return json.Unmarshal(raw, &struct{ Counterparty, Remittance *string }{&d.Counterparty, &d.Remittance})
}

func truncate(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// Handler ingests imported bank transactions (idempotent). Malformed events are skipped; store
// errors are retried by the consumer.
func Handler(s *Service, log *slog.Logger) kafkax.EventFunc {
	return func(ctx context.Context, ev cloudevent.Event) error {
		if ev.Type != EventImported {
			return nil
		}
		var d importedData
		if err := ev.Decode(&d); err != nil || d.TransactionID == "" || len(d.TransactionID) > 128 ||
			!arn.ValidSlug(d.SiteID) || !valid.Date(d.BookingDate) {
			log.WarnContext(ctx, "dropping malformed bank transaction", "event", ev.ID)
			return nil
		}
		if err := s.openEvent(&d); err != nil {
			return err
		}
		return s.Ingest(ctx, Transaction{ID: d.TransactionID, AccountID: d.AccountID, SiteID: d.SiteID, AmountCents: d.AmountCents,
			Currency: d.Currency, BookingDate: d.BookingDate, Counterparty: truncate(d.Counterparty, maxCounterparty),
			Remittance: truncate(d.Remittance, maxRemittance)})
	}
}
