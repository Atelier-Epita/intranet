package order

import (
	"context"
	"errors"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// FinanceEvent is the data of a finance.quote.* or finance.invoice.* event about a document
// linked to an order.
type FinanceEvent struct {
	Type       string `json:"-"`
	OrderID    string `json:"order_id"`
	QuoteID    string `json:"quote_id"`
	InvoiceID  string `json:"invoice_id"`
	Kind       string `json:"kind"`
	Status     string `json:"status"`
	Number     string `json:"number"`
	GrossCents int64  `json:"gross_cents"`
	PaidCents  int64  `json:"paid_cents"`
}

func (e FinanceEvent) deleted() bool { return strings.HasSuffix(e.Type, ".deleted") }

// Sync applies a finance event to the order the document belongs to: numbers, statuses and paid
// amounts are mirrored, a deleted draft invoice releases its quantities, a credit note is listed
// and an invoice converted from an order quote bills what was left. Unknown orders are ignored.
func (s *Service) Sync(ctx context.Context, e FinanceEvent) error {
	if !ids.Valid(e.OrderID) {
		return nil
	}
	_, err := s.mutate(ctx, e.OrderID, write{action: "sync", event: "documents_updated"}, func(o *Order) error {
		if e.InvoiceID == "" {
			return syncQuote(o, e)
		}
		return s.syncInvoice(o, e)
	})
	if errors.Is(err, errSkip) || problem.From(err).Code == "order_not_found" {
		return nil
	}
	return err
}

func syncQuote(o *Order, e FinanceEvent) error {
	i := o.docIndex(func(d Document) bool { return d.Kind == DocQuote && d.ID == e.QuoteID })
	if i < 0 {
		return errSkip
	}
	d := &o.Documents[i]
	if e.deleted() {
		d.Deleted = true
		return nil
	}
	if d.Number == e.Number && d.Status == e.Status && d.GrossCents == e.GrossCents {
		return errSkip
	}
	d.Number, d.Status, d.GrossCents = e.Number, e.Status, e.GrossCents
	return nil
}

func (s *Service) syncInvoice(o *Order, e FinanceEvent) error {
	i := o.docIndex(func(d Document) bool { return d.ID == e.InvoiceID })
	switch {
	case i >= 0 && e.deleted():
		if o.Documents[i].Deleted {
			return errSkip
		}
		o.Documents[i].Deleted = true
		bill(o, o.Documents[i].Lines, -1)
		return nil
	case i >= 0:
		d := &o.Documents[i]
		if d.Number == e.Number && d.Status == e.Status && d.GrossCents == e.GrossCents && d.PaidCents == e.PaidCents {
			return errSkip
		}
		d.Number, d.Status, d.GrossCents, d.PaidCents = e.Number, e.Status, e.GrossCents, e.PaidCents
		return nil
	case e.deleted():
		return errSkip
	case e.Kind == DocCreditNote:
		o.Documents = append(o.Documents, Document{Key: ids.New(), ID: e.InvoiceID, Kind: DocCreditNote, Number: e.Number,
			Status: e.Status, GrossCents: e.GrossCents, Revision: o.Revision, CreatedAt: s.Clock.Now()})
		return nil
	case e.QuoteID != "" && o.docIndex(func(d Document) bool { return d.Kind == DocQuote && d.ID == e.QuoteID }) >= 0:
		lines := remainder(*o)
		bill(o, lines, 1)
		o.Documents = append(o.Documents, Document{Key: ids.New(), ID: e.InvoiceID, Kind: DocInvoice, Mode: ModeQuote,
			Number: e.Number, Status: e.Status, GrossCents: e.GrossCents, Lines: lines, Revision: o.Revision, CreatedAt: s.Clock.Now()})
		return nil
	}
	return errSkip
}
