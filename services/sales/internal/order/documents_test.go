package order

import (
	"slices"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/pricing"
	"github.com/Atelier-Epita/intranet/services/sales/internal/promotion"
)

// sample is an order of 10 polos (20 % VAT, 15 € each) and 2 books (5.5 % VAT, 30 € each) with a
// 10 % promotion on the whole order: 210 € of goods, 21 € off.
func sample() Order {
	o := Order{ID: "o1", Number: "C-PARIS-2026-0001", Status: StatusConfirmed, CustomerID: "c1", Promotions: []promotion.Applied{},
		Lines: []Line{
			{ID: "polo", Description: "Polo", Details: "Taille : M", Quantity: 10, UnitPriceCents: 1500, VATRateBP: 2000, Sourcing: SourcingResold},
			{ID: "book", Description: "Livre", Quantity: 2, UnitPriceCents: 3000, VATRateBP: 550, Sourcing: SourcingResold},
		}}
	for i := range o.Lines {
		o.Lines[i].NetCents = pricing.LineNet(o.Lines[i].Quantity, o.Lines[i].UnitPriceCents, 0)
	}
	o.Promotions = []promotion.Applied{promotion.Snapshot(promotion.Promotion{ID: "p", Name: "Rentrée", Code: "RENTREE", Kind: promotion.KindPercent,
		Value: 1000, Scope: promotion.ScopeOrder, Stacking: promotion.Exclusive}, nil)}
	price(&o, nil, map[string]string{})
	return o
}

// nets returns the net amount per VAT rate of finance lines (quantities in milli-units).
func nets(lines []FinanceLine) map[int]int64 {
	out := map[int]int64{}
	for _, l := range lines {
		out[l.VATRateBP] += l.Quantity * l.UnitPriceCents * int64(pricing.FullBP-l.DiscountBP) / (1000 * pricing.FullBP)
	}
	return out
}

func total(m map[int]int64) (n int64) {
	for _, v := range m {
		n += v
	}
	return n
}

// issue stores a drafted invoice on the order as created in finance.
func issue(o *Order, d draft, id string) {
	d.doc.Key, d.doc.ID, d.doc.Status = id, id, "issued"
	o.Documents = append(o.Documents, d.doc)
	bill(o, d.doc.Lines, 1)
}

func TestSamplePricing(t *testing.T) {
	o := sample()
	if o.Totals.GoodsCents != 21000 || o.Totals.DiscountCents != 2100 || o.Totals.NetCents != 18900 ||
		o.Lines[0].DiscountCents != 1500 || o.Lines[1].DiscountCents != 600 {
		t.Fatalf("totals %+v lines %+v", o.Totals, o.Lines)
	}
}

func TestQuoteDraft(t *testing.T) {
	o := sample()
	d := quoteDraft(o)
	if d.doc.Kind != DocQuote || len(d.lines) != 4 {
		t.Fatalf("lines %+v", d.lines)
	}
	if d.lines[0].Description != "Polo — Taille : M" || d.lines[0].Quantity != 10_000 {
		t.Errorf("line 0 %+v", d.lines[0])
	}
	adj := d.lines[2:]
	if adj[0].Kind != AdjustmentKind || adj[0].Quantity != -1000 || adj[0].UnitPriceCents != 1500 || adj[0].VATRateBP != 2000 ||
		adj[1].UnitPriceCents != 600 || adj[1].VATRateBP != 550 || !strings.Contains(adj[0].Description, "Rentrée") ||
		!strings.Contains(adj[0].Description, "(RENTREE)") {
		t.Errorf("adjustments %+v", adj)
	}
	n := nets(d.lines)
	if n[2000] != 13500 || n[550] != 5400 || total(n) != o.Totals.NetCents {
		t.Errorf("finance nets %v differ from the order totals %+v", n, o.Totals)
	}
}

func TestDepositThenDeliveriesThenFinal(t *testing.T) {
	o := sample()
	dep, err := depositDraft(o, 3000)
	if err != nil {
		t.Fatal(err)
	}
	if len(dep.lines) != 2 || dep.lines[0].UnitPriceCents != 4050 || dep.lines[1].UnitPriceCents != 1620 ||
		!strings.Contains(dep.lines[0].Description, "Acompte de 30 % sur la commande C-PARIS-2026-0001 (TVA 20 %)") ||
		!strings.Contains(dep.lines[1].Description, "(TVA 5.5 %)") {
		t.Fatalf("deposit lines %+v", dep.lines)
	}
	dep.doc.Number = "F-2026-0001"
	issue(&o, dep, "dep")
	if o.depositBP() != 3000 || depositsLeft(o)[2000] != 4050 {
		t.Fatalf("deposits %d %v", o.depositBP(), depositsLeft(o))
	}

	d1, err := invoiceDraft(o, InvoiceRequest{Mode: ModeDelivery, Lines: []DocLine{{LineID: "polo", Quantity: 4}}})
	if err != nil {
		t.Fatal(err)
	}
	n1 := nets(d1.lines)
	last := d1.lines[len(d1.lines)-1]
	if last.Kind != AdjustmentKind || last.UnitPriceCents != 1620 || !strings.Contains(last.Description, "F-2026-0001") ||
		n1[2000] != 6000-600-1620 || d1.doc.Lines[0].DiscountCents != 600 {
		t.Fatalf("delivery %+v nets %v", d1.lines, n1)
	}
	issue(&o, d1, "d1")
	if l, _ := o.Line("polo"); l.InvoicedQuantity != 4 || l.InvoicedDiscountCents != 600 {
		t.Fatalf("polo %+v", l)
	}

	d2, err := invoiceDraft(o, InvoiceRequest{Mode: ModeFull})
	if err != nil {
		t.Fatal(err)
	}
	n2 := nets(d2.lines)
	if n2[2000] != 9000-900-2430 || n2[550] != 6000-600-1620 {
		t.Fatalf("final nets %v lines %+v", n2, d2.lines)
	}
	issue(&o, d2, "d2")
	if all := total(nets(dep.lines)) + total(n1) + total(n2); all != o.Totals.NetCents {
		t.Fatalf("invoices total %d, order net %d", all, o.Totals.NetCents)
	}
	for _, l := range o.Lines {
		if l.InvoicedQuantity != l.Quantity || l.InvoicedDiscountCents != l.DiscountCents {
			t.Errorf("line %s not fully billed: %+v", l.ID, l)
		}
	}
	_, err = invoiceDraft(o, InvoiceRequest{Mode: ModeFull})
	if problem.From(err).Code != "nothing_to_invoice" {
		t.Fatalf("invoiced twice: %v", err)
	}
}

func TestDepositRules(t *testing.T) {
	o := sample()
	for _, bp := range []int{0, -5, 10_001} {
		if _, err := depositDraft(o, bp); problem.From(err).Fields["deposit_bp"] != "range" {
			t.Errorf("bp %d: %v", bp, err)
		}
	}
	d, _ := depositDraft(o, 6000)
	issue(&o, d, "a")
	if _, err := depositDraft(o, 5000); problem.From(err).Fields["deposit_bp"] != "range" {
		t.Errorf("deposits above 100 %%: %v", err)
	}
	o.Documents[0].Deleted = true
	if got, err := depositDraft(o, 5000); err != nil || got.doc.DepositBP != 5000 {
		t.Errorf("a deleted deposit no longer counts: %v", err)
	}
	if left := depositsLeft(o); len(left) != 0 && left[2000] != 0 {
		t.Errorf("deleted deposit still left: %v", left)
	}
	o.Documents[0].Deleted = false
	inv, _ := invoiceDraft(o, InvoiceRequest{Mode: ModeDelivery, Lines: []DocLine{{LineID: "book", Quantity: 1}}})
	issue(&o, inv, "b")
	if _, err := depositDraft(o, 100); problem.From(err).Code != "deposit_after_invoice" {
		t.Errorf("deposit after an invoice: %v", err)
	}
	empty := Order{Totals: pricing.Totals{Breakdown: []pricing.RateTotal{}}}
	if _, err := depositDraft(empty, 1000); problem.From(err).Code != "nothing_to_invoice" {
		t.Errorf("empty order: %v", err)
	}
}

func TestBillingValidation(t *testing.T) {
	o := sample()
	o.Lines = append(o.Lines, Line{ID: "part", ParentLineID: "polo", PerParent: 2, Quantity: 20, Description: "Étiquette", VATRateBP: 2000})
	for name, req := range map[string]InvoiceRequest{
		"unknown":   {Mode: ModeDelivery, Lines: []DocLine{{LineID: "zz", Quantity: 1}}},
		"component": {Mode: ModeDelivery, Lines: []DocLine{{LineID: "part", Quantity: 1}}},
		"too many":  {Mode: ModeDelivery, Lines: []DocLine{{LineID: "polo", Quantity: 11}}},
		"zero":      {Mode: ModeDelivery, Lines: []DocLine{{LineID: "polo", Quantity: 0}}},
		"duplicate": {Mode: ModeDelivery, Lines: []DocLine{{LineID: "polo", Quantity: 1}, {LineID: "polo", Quantity: 1}}},
	} {
		if _, err := invoiceDraft(o, req); problem.From(err).Status != 422 {
			t.Errorf("%s accepted: %v", name, err)
		}
	}
	d, err := invoiceDraft(o, InvoiceRequest{Mode: ModeDelivery, Lines: []DocLine{{LineID: "polo", Quantity: 3}}})
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(d.doc.Lines, func(l DocLine) bool { return l.LineID == "part" })
	if i < 0 || d.doc.Lines[i].Quantity != 6 || d.lines[1].Description != "Étiquette" || d.lines[1].ParentID != "polo" || d.lines[1].UnitPriceCents != 0 {
		t.Fatalf("component follows its bundle: %+v %+v", d.doc.Lines, d.lines)
	}
	bill(&o, d.doc.Lines, 1)
	bill(&o, d.doc.Lines, -1)
	bill(&o, d.doc.Lines, -1)
	if l, _ := o.Line("part"); l.InvoicedQuantity != 0 {
		t.Errorf("released below zero: %+v", l)
	}
}

func TestRemainderAndCustomerSupplied(t *testing.T) {
	o := sample()
	o.Lines[0].InvoicedQuantity, o.Lines[0].InvoicedDiscountCents = 4, 600
	rem := remainder(o)
	if len(rem) != 2 || rem[0].Quantity != 6 || rem[0].DiscountCents != 900 || rem[1].Quantity != 2 {
		t.Fatalf("remainder %+v", rem)
	}
	o.Lines[0].Sourcing = SourcingCustomerSupplied
	if got := describe(o.Lines[0]); !strings.HasSuffix(got, "(fourni par le client)") {
		t.Errorf("describe %q", got)
	}
	if operationCategory(o) != "mixed" {
		t.Errorf("category %s", operationCategory(o))
	}
	o.Lines[1].Sourcing = SourcingServiceOnly
	if operationCategory(o) != "services" {
		t.Errorf("category %s", operationCategory(o))
	}
	o.Lines[0].Sourcing, o.Lines[1].Sourcing = SourcingResold, SourcingResold
	if operationCategory(o) != "goods" {
		t.Errorf("category %s", operationCategory(o))
	}
}

func TestInvoiceable(t *testing.T) {
	o := sample()
	for status, code := range map[string]string{StatusDraft: "order_not_confirmed", StatusClosed: "order_locked", StatusCancelled: "order_locked"} {
		o.Status = status
		if problem.From(invoiceable(o)).Code != code {
			t.Errorf("%s: %v", status, invoiceable(o))
		}
	}
	o.Status, o.CustomerID = StatusReady, ""
	if problem.From(invoiceable(o)).Fields["customer_id"] != "required" {
		t.Error("customer required")
	}
	o.CustomerID = "c"
	if invoiceable(o) != nil {
		t.Error("ready order refused")
	}
}
