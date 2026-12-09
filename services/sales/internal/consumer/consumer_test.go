package consumer

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"testing"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
)

type recorder struct {
	events []order.FinanceEvent
	caller principal.Principal
}

func (r *recorder) Sync(ctx context.Context, e order.FinanceEvent) error {
	r.events = append(r.events, e)
	r.caller = principal.FromContext(ctx)
	return nil
}

func record(t *testing.T, typ string, data any) *kgo.Record {
	t.Helper()
	ev, err := cloudevent.New(context.Background(), "finance", typ, "subject", data)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(ev)
	if err != nil {
		t.Fatal(err)
	}
	return &kgo.Record{Topic: "finance.invoice.v1", Value: b}
}

func TestHandler(t *testing.T) {
	r := &recorder{}
	h := Handler(r, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx := context.Background()
	handle := func(rec *kgo.Record) {
		t.Helper()
		if err := h(ctx, rec); err != nil {
			t.Fatal(err)
		}
	}
	handle(record(t, "finance.invoice.issued", map[string]any{"invoice_id": "inv", "order_id": "ord", "quote_id": "q", "kind": "invoice",
		"status": "issued", "number": "F-1", "credited_id": "c", "gross_cents": 1200, "paid_cents": 200}))
	want := order.FinanceEvent{Type: "finance.invoice.issued", OrderID: "ord", QuoteID: "q", InvoiceID: "inv", Kind: "invoice", Status: "issued",
		Number: "F-1", CreditedID: "c", GrossCents: 1200, PaidCents: 200}
	if len(r.events) != 1 || r.events[0] != want || r.caller.Kind != principal.KindService || r.caller.ID != "sales" {
		t.Fatalf("event %+v caller %+v", r.events, r.caller)
	}
	handle(record(t, "finance.quote.converted", map[string]any{"quote_id": "q", "invoice_id": "inv", "order_id": "ord", "status": "accepted"}))
	if got := r.events[1]; got.InvoiceID != "" || got.QuoteID != "q" {
		t.Fatalf("a quote event is about the quote: %+v", got)
	}
	n := len(r.events)
	handle(record(t, "finance.invoice.created", map[string]any{"invoice_id": "inv"}))
	handle(record(t, "finance.payment.recorded", map[string]any{"order_id": "ord"}))
	handle(&kgo.Record{Topic: "finance.invoice.v1", Value: []byte("{")})
	handle(&kgo.Record{Topic: "finance.invoice.v1", Value: []byte(`{"type":"finance.invoice.issued","data":"x"}`)})
	if len(r.events) != n {
		t.Fatalf("unrelated or malformed events were applied: %+v", r.events[n:])
	}
}
