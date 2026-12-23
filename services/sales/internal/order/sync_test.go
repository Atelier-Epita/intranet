package order_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
)

func (s *shop) load(t *testing.T, id string) order.Order {
	t.Helper()
	o, err := s.Orders.Load(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func TestSyncMirrorsInvoiceNumbersStatusesAndPayments(t *testing.T) {
	s := newShop(t)
	o, err := s.Orders.GenerateInvoice(ctx, s.club(t), order.InvoiceRequest{Mode: order.ModeFull})
	if err != nil {
		t.Fatal(err)
	}
	doc := o.Documents[0]
	issued := order.FinanceEvent{Type: "finance.invoice.issued", OrderID: o.ID, InvoiceID: doc.ID, Kind: "invoice", Status: "issued",
		Number: "F-2026-0042", GrossCents: 13824}
	if err := s.Orders.Sync(ctx, issued); err != nil {
		t.Fatal(err)
	}
	got := s.load(t, o.ID)
	if d := got.Documents[0]; d.Number != "F-2026-0042" || d.Status != "issued" || d.GrossCents != 13824 || got.Version != o.Version+1 {
		t.Fatalf("issued %+v", got.Documents[0])
	}
	if err := s.Orders.Sync(ctx, issued); err != nil || s.load(t, o.ID).Version != got.Version {
		t.Fatalf("an unchanged event must not write: %v", err)
	}
	issued.Type, issued.Status, issued.PaidCents = "finance.invoice.updated", "partially_paid", 5000
	if err := s.Orders.Sync(ctx, issued); err != nil {
		t.Fatal(err)
	}
	if d := s.load(t, o.ID).Documents[0]; d.Status != "partially_paid" || d.PaidCents != 5000 {
		t.Fatalf("paid %+v", d)
	}
	if len(s.Published(t, "sales.order.v1", "sales.order.documents_updated")) != 2 {
		t.Fatal("syncs not published")
	}
}

func TestSyncReleasesADeletedDraftInvoice(t *testing.T) {
	s := newShop(t)
	o, err := s.Orders.GenerateInvoice(ctx, s.club(t), order.InvoiceRequest{Mode: order.ModeFull})
	if err != nil {
		t.Fatal(err)
	}
	gone := order.FinanceEvent{Type: "finance.invoice.deleted", OrderID: o.ID, InvoiceID: o.Documents[0].ID, Kind: "invoice", Status: "draft"}
	if err := s.Orders.Sync(ctx, gone); err != nil {
		t.Fatal(err)
	}
	got := s.load(t, o.ID)
	if !got.Documents[0].Deleted || len(got.Live()) != 0 || got.HasInvoices() {
		t.Fatalf("documents %+v", got.Documents)
	}
	for _, l := range got.Lines {
		if l.InvoicedQuantity != 0 || l.InvoicedDiscountCents != 0 {
			t.Fatalf("not released: %+v", l)
		}
	}
	if err := s.Orders.Sync(ctx, gone); err != nil {
		t.Fatalf("deleted twice: %v", err)
	}
	if _, err := s.Orders.GenerateInvoice(ctx, got, order.InvoiceRequest{Mode: order.ModeFull}); err != nil {
		t.Fatalf("invoicing again after the release: %v", err)
	}
}

func TestSyncListsCreditNotesAndConvertedQuotes(t *testing.T) {
	s := newShop(t)
	o, err := s.Orders.GenerateQuote(ctx, s.club(t))
	if err != nil {
		t.Fatal(err)
	}
	quote := o.Documents[0]
	if err := s.Orders.Sync(ctx, order.FinanceEvent{Type: "finance.quote.status_changed", OrderID: o.ID, QuoteID: quote.ID, Status: "signed",
		Number: quote.Number, GrossCents: 13824}); err != nil {
		t.Fatal(err)
	}
	if d := s.load(t, o.ID).Documents[0]; d.Status != "signed" || d.GrossCents != 13824 {
		t.Fatalf("quote %+v", d)
	}
	invoiceID := ids.New()
	convert := order.FinanceEvent{Type: "finance.invoice.created", OrderID: o.ID, InvoiceID: invoiceID, QuoteID: quote.ID, Kind: "invoice",
		Status: "draft", GrossCents: 13824}
	if err := s.Orders.Sync(ctx, convert); err != nil {
		t.Fatal(err)
	}
	got := s.load(t, o.ID)
	if len(got.Documents) != 2 || got.Documents[1].Mode != order.ModeQuote || got.Documents[1].ID != invoiceID || len(got.Documents[1].Lines) != 2 {
		t.Fatalf("converted %+v", got.Documents)
	}
	for _, l := range got.Lines {
		if l.InvoicedQuantity != l.Quantity {
			t.Errorf("converted invoice bills everything: %+v", l)
		}
	}
	if err := s.Orders.Sync(ctx, convert); err != nil || len(s.load(t, o.ID).Documents) != 2 {
		t.Fatal("conversion recorded twice")
	}

	credit := order.FinanceEvent{Type: "finance.invoice.created", OrderID: o.ID, InvoiceID: ids.New(), Kind: "credit_note", Status: "draft",
		GrossCents: 1000}
	if err := s.Orders.Sync(ctx, credit); err != nil {
		t.Fatal(err)
	}
	if d := s.load(t, o.ID).Documents; len(d) != 3 || d[2].Kind != order.DocCreditNote {
		t.Fatalf("credit note %+v", d)
	}
	if err := s.Orders.Sync(ctx, order.FinanceEvent{Type: "finance.quote.deleted", OrderID: o.ID, QuoteID: quote.ID}); err != nil {
		t.Fatal(err)
	}
	if !s.load(t, o.ID).Documents[0].Deleted {
		t.Fatal("deleted quote kept")
	}
}

func TestSyncIgnoresWhatItDoesNotKnow(t *testing.T) {
	s := newShop(t)
	o := s.club(t)
	for name, e := range map[string]order.FinanceEvent{
		"no order":             {Type: "finance.invoice.created", InvoiceID: ids.New()},
		"unknown order":        {Type: "finance.invoice.issued", OrderID: ids.New(), InvoiceID: ids.New()},
		"our own new invoice":  {Type: "finance.invoice.created", OrderID: o.ID, InvoiceID: ids.New(), Kind: "invoice", Status: "draft"},
		"deleted unknown":      {Type: "finance.invoice.deleted", OrderID: o.ID, InvoiceID: ids.New()},
		"quote not generated":  {Type: "finance.quote.updated", OrderID: o.ID, QuoteID: ids.New()},
		"converted other base": {Type: "finance.invoice.created", OrderID: o.ID, InvoiceID: ids.New(), QuoteID: ids.New(), Kind: "invoice"},
	} {
		if err := s.Orders.Sync(ctx, e); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if got := s.load(t, o.ID); got.Version != o.Version || len(got.Documents) != 0 {
		t.Fatalf("order changed: %+v", got)
	}
}

func TestMigrateQuoteStatus(t *testing.T) {
	s := newShop(t)
	o, err := s.Orders.GenerateQuote(ctx, s.club(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Orders.Sync(ctx, order.FinanceEvent{Type: "finance.quote.status_changed", OrderID: o.ID, QuoteID: o.Documents[0].ID,
		Status: "accepted", Number: "D-1"}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []int64{1, 0} {
		if n, err := s.Orders.MigrateQuoteStatus(ctx); err != nil || n != want {
			t.Fatalf("migrated %d %v, want %d", n, err, want)
		}
	}
	if d := s.load(t, o.ID).Documents[0]; d.Status != "signed" {
		t.Fatalf("status %s", d.Status)
	}
}
