package consumer_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/consumer"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

func TestHandler(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Seller)
	p, err := e.Catalog.CreateProduct(ctx, catalog.ProductInput{SKU: "P", Name: "Polo", Kind: catalog.KindGood, PriceCents: 1000, VATRateBP: 2000, Active: true})
	if err != nil {
		t.Fatal(err)
	}
	o, err := e.Orders.Prepare(ctx, order.Input{SiteID: "paris", CustomerID: testenv.Customer, Lines: []order.LineInput{{ProductID: p.ID, Quantity: 1}}})
	if err == nil {
		o, err = e.Orders.Create(ctx, o)
	}
	if err == nil {
		o, err = e.Orders.GenerateQuote(ctx, o)
	}
	if err != nil {
		t.Fatal(err)
	}
	quote := o.Documents[0].ID

	h := consumer.Handler(e.Orders, testkit.Logger())
	handle := func(typ string, data any) order.Order {
		t.Helper()
		ev, err := cloudevent.New(t.Context(), "finance", typ, "subject", data)
		if err != nil {
			t.Fatal(err)
		}
		if err := h(ctx, ev); err != nil {
			t.Fatal(err)
		}
		got, err := e.Orders.Load(ctx, o.ID)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	// A quote event is about the quote, even when it names the invoice made from it.
	got := handle("finance.quote.converted", map[string]any{"quote_id": quote, "invoice_id": "inv", "order_id": o.ID, "status": "accepted",
		"number": "D-7", "gross_cents": 1200})
	if len(got.Documents) != 1 || got.Documents[0].Status != "accepted" || got.Documents[0].Number != "D-7" || got.Documents[0].GrossCents != 1200 {
		t.Fatalf("quote %+v", got.Documents)
	}
	got = handle("finance.invoice.created", map[string]any{"quote_id": quote, "invoice_id": "inv", "order_id": o.ID, "kind": "invoice", "status": "draft"})
	if len(got.Documents) != 2 || got.Documents[1].ID != "inv" {
		t.Fatalf("invoice %+v", got.Documents)
	}
	got = handle("finance.invoice.updated", map[string]any{"invoice_id": "inv", "order_id": o.ID, "kind": "invoice", "status": "partially_paid", "paid_cents": 200})
	if got.Documents[1].PaidCents != 200 || got.Documents[1].Status != "partially_paid" {
		t.Fatalf("payment %+v", got.Documents[1])
	}

	version := got.Version
	handle("finance.invoice.updated", map[string]any{"invoice_id": "inv", "status": "paid"})
	handle("finance.payment.recorded", map[string]any{"invoice_id": "inv", "order_id": o.ID, "status": "paid"})
	if got = handle("finance.invoice.updated", "malformed"); got.Version != version {
		t.Fatalf("unrelated or malformed events were applied: %+v", got.Documents)
	}
}
