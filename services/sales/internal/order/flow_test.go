package order_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/promotion"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

// club is a confirmed order of 10 polos and an embroidery with a 10 % promotion.
func (s *shop) club(t *testing.T) order.Order {
	t.Helper()
	p := s.promo(t, promotion.Input{Name: "Rentrée", Kind: promotion.KindPercent, Value: 1000, Scope: promotion.ScopeOrder})
	in := s.input(s.poloLine("POLO-M", 10), order.LineInput{ProductID: s.Embroidery.ID, Quantity: 1})
	in.Promotions = []order.PromotionInput{{PromotionID: p.ID}}
	return s.confirmed(t, in)
}

func TestGenerateQuote(t *testing.T) {
	s := newShop(t)
	o := s.create(t, s.input(s.poloLine("POLO-M", 2)))
	o, err := s.Orders.GenerateQuote(ctx, o)
	if err != nil || len(o.Documents) != 1 || len(s.Finance.Quotes) != 1 {
		t.Fatalf("quote %v %+v", err, o.Documents)
	}
	q, in := o.Documents[0], s.Finance.Quotes[0]
	if q.Kind != order.DocQuote || q.ID == "" || q.Number != "D-0001" || q.Status != "draft" || q.Key == "" || q.Revision != 0 {
		t.Fatalf("document %+v", q)
	}
	if in.OrderID != o.ID || in.SiteID != "paris" || in.CustomerID != testenv.Customer || in.Subject != "Commande C-PARIS-2026-0001 — Tenues du club" ||
		in.ValidUntil != "2027-01-08" || len(in.Lines) != 1 || in.Lines[0].Quantity != 2000 || in.Lines[0].UnitPriceCents != 1200 {
		t.Fatalf("finance input %+v", in)
	}
	if len(s.Audits(t, "sales.order.generate_quote")) != 1 || len(s.Published(t, "sales.order.v1", "sales.order.document_added")) != 1 {
		t.Fatal("quote not audited or published")
	}
	s.Finance.Fail = problem.Forbidden("finance permission required")
	code(t, mustFail(s.Orders.GenerateQuote(ctx, o)), "forbidden")
	if got, _ := s.Orders.Load(ctx, o.ID); len(got.Documents) != 1 {
		t.Fatal("failed quote recorded")
	}
	empty := s.create(t, order.Input{SiteID: "paris"})
	field(t, mustFail(s.Orders.GenerateQuote(ctx, empty)), "lines", "count")
	closed := s.club(t)
	for _, to := range []string{order.StatusInProduction, order.StatusReady, order.StatusDelivered, order.StatusClosed} {
		closed, _ = s.Orders.ChangeStatus(ctx, closed, to)
	}
	code(t, mustFail(s.Orders.GenerateQuote(ctx, closed)), "order_locked")
}

func TestInvoicingDepositsDeliveriesAndFinal(t *testing.T) {
	s := newShop(t)
	draft := s.create(t, s.input(s.poloLine("POLO-M", 1)))
	code(t, mustFail(s.Orders.GenerateInvoice(ctx, draft, order.InvoiceRequest{Mode: order.ModeFull})), "order_not_confirmed")
	o := s.club(t)

	field(t, mustFail(s.Orders.GenerateInvoice(ctx, o, order.InvoiceRequest{Mode: "bogus"})), "mode", "oneof")
	field(t, mustFail(s.Orders.GenerateInvoice(ctx, o, order.InvoiceRequest{Mode: order.ModeFull, ServiceDate: "x"})), "service_date", "date")
	o, err := s.Orders.GenerateInvoice(ctx, o, order.InvoiceRequest{Mode: order.ModeDeposit, DepositBP: 3000, Notes: "Acompte"})
	if err != nil || len(o.Documents) != 1 {
		t.Fatalf("deposit %v", err)
	}
	dep := o.Documents[0]
	if dep.Mode != order.ModeDeposit || dep.Status != "draft" || dep.ID == "" || dep.Number != "F-0001" || dep.DepositBP != 3000 ||
		len(dep.Deposits) != 1 || dep.Deposits[0].Cents != 3456 || len(s.Finance.Invoices) != 1 || s.Finance.Invoices[0].Notes != "Acompte" ||
		s.Finance.Invoices[0].OperationCategory != "mixed" {
		t.Fatalf("deposit invoice %+v %+v", dep, s.Finance.Invoices[0])
	}

	o, err = s.Orders.GenerateInvoice(ctx, o, order.InvoiceRequest{Mode: order.ModeDelivery, Lines: []order.DocLine{{LineID: o.Lines[0].ID, Quantity: 4}}, ServiceDate: "2026-12-20"})
	if err != nil || o.Lines[0].InvoicedQuantity != 4 || o.Lines[0].InvoicedDiscountCents != 480 || o.Lines[1].InvoicedQuantity != 0 {
		t.Fatalf("delivery %v %+v", err, o.Lines)
	}
	in := s.Finance.LastInvoice()
	last := in.Lines[len(in.Lines)-1]
	if in.ServiceDate != "2026-12-20" || last.Kind != order.AdjustmentKind || last.UnitPriceCents <= 0 || last.Quantity != -1000 {
		t.Fatalf("delivery lines %+v", in.Lines)
	}

	o, err = s.Orders.GenerateInvoice(ctx, o, order.InvoiceRequest{Mode: order.ModeFull})
	if err != nil || len(o.Documents) != 3 {
		t.Fatalf("final %v", err)
	}
	for _, l := range o.Lines {
		if l.InvoicedQuantity != l.Quantity || l.InvoicedDiscountCents != l.DiscountCents {
			t.Errorf("line %s not fully invoiced: %+v", l.Description, l)
		}
	}
	code(t, mustFail(s.Orders.GenerateInvoice(ctx, o, order.InvoiceRequest{Mode: order.ModeFull})), "nothing_to_invoice")
	if len(s.Audits(t, "sales.order.generate_invoice")) != 3 || len(s.Published(t, "sales.order.v1", "sales.order.invoice_requested")) != 3 {
		t.Fatal("invoices not audited or published")
	}

	field(t, mustFail(s.Orders.Update(ctx, o, s.input(order.LineInput{ID: o.Lines[0].ID, ProductID: s.Polo.ID, VariantSKU: "POLO-M", Quantity: 3}))), "reason", "required")
	amend := s.input(order.LineInput{ID: o.Lines[0].ID, ProductID: s.Polo.ID, VariantSKU: "POLO-M", Quantity: 3})
	amend.Reason = "Moins de polos"
	err = mustFail(s.Orders.Update(ctx, o, amend))
	field(t, err, "lines[0].quantity", "below_invoiced")
	field(t, err, "lines", "invoiced_removed")
	amend.Lines = []order.LineInput{{ID: o.Lines[0].ID, ProductID: s.Polo.ID, VariantSKU: "POLO-M", Quantity: 10}, {ID: o.Lines[1].ID, ProductID: s.Embroidery.ID, Quantity: 1}}
	amend.CustomerID = ids.New()
	field(t, mustFail(s.Orders.Update(ctx, o, amend)), "customer_id", "invoiced")
	amend.CustomerID = testenv.Customer
	amend.Lines[0].ProductID = s.Pack.ID
	field(t, mustFail(s.Orders.Update(ctx, o, amend)), "lines[0].product_id", "invoiced")
}

func TestFailedInvoiceReleasesTheBilledQuantities(t *testing.T) {
	s := newShop(t)
	o := s.club(t)
	s.Finance.Fail = errors.New("boom")
	if _, err := s.Orders.GenerateInvoice(ctx, o, order.InvoiceRequest{Mode: order.ModeFull}); err == nil {
		t.Fatal("finance failure hidden")
	}
	got, err := s.Orders.Load(ctx, o.ID)
	if err != nil || len(got.Documents) != 0 {
		t.Fatalf("documents %v %v", err, got.Documents)
	}
	for _, l := range got.Lines {
		if l.InvoicedQuantity != 0 || l.InvoicedDiscountCents != 0 {
			t.Fatalf("quantities not released: %+v", l)
		}
	}
	if len(s.Published(t, "sales.order.v1", "sales.order.invoice_failed")) != 1 {
		t.Fatal("release not published")
	}
	if _, err := s.Orders.GenerateInvoice(ctx, got, order.InvoiceRequest{Mode: order.ModeFull}); err != nil {
		t.Fatalf("retry: %v", err)
	}
}

func TestTwoInvoicesCannotBillTheSameUnits(t *testing.T) {
	s := newShop(t)
	o := s.club(t)
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = s.Orders.GenerateInvoice(ctx, o, order.InvoiceRequest{Mode: order.ModeFull})
		}()
	}
	wg.Wait()
	ok := 0
	for _, err := range errs {
		if err == nil {
			ok++
		} else if problem.From(err).Code != "nothing_to_invoice" {
			t.Errorf("unexpected error %v", err)
		}
	}
	if got, _ := s.Orders.Load(ctx, o.ID); ok != 1 || len(got.Live()) != 1 || len(s.Finance.Invoices) != 1 {
		t.Fatalf("%d invoices succeeded, %d documents", ok, len(got.Live()))
	}
}
