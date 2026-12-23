package order

import (
	"fmt"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/pricing"
	"github.com/Atelier-Epita/intranet/services/sales/internal/promotion"
)

// nested sells 7 sweatshirts (odd prices and line discounts) with a quote, two metres of thread per
// quote, a bundled label and a book at another rate as options, under two promotions.
func nested() Order {
	o := Order{ID: "o", Number: "C-1", Status: StatusConfirmed, CustomerID: "c", Lines: []Line{
		{ID: "sweat", Description: "Sweat", Quantity: 7, UnitPriceCents: 1999, VATRateBP: 2000, DiscountBP: 333, Sourcing: SourcingResold},
		{ID: "label", Kind: KindComponent, ParentLineID: "sweat", PerParent: 2, Description: "Étiquette", Quantity: 14, VATRateBP: 2000, Sourcing: SourcingResold},
		{ID: "quote", Kind: KindOption, ParentLineID: "sweat", PerParent: 1, Description: "Citation", Quantity: 7, UnitPriceCents: 777, VATRateBP: 2000, DiscountBP: 1250},
		{ID: "thread", Kind: KindOption, ParentLineID: "quote", PerParent: 2, Description: "Fil", Quantity: 14, UnitPriceCents: 33, VATRateBP: 2000, DiscountBP: 500},
		{ID: "book", Kind: KindOption, ParentLineID: "sweat", PerParent: 3, Description: "Livret", Quantity: 21, UnitPriceCents: 105, VATRateBP: 550, DiscountBP: 777},
		{ID: "alone", Description: "Frais", Quantity: 1, UnitPriceCents: 4321, VATRateBP: 2000},
	}}
	reprice(&o)
	snap := func(id string, kind string, value int64, scope string, lines ...string) promotion.Applied {
		return promotion.Snapshot(promotion.Promotion{ID: id, Name: id, Kind: kind, Value: value, Scope: scope, Stacking: promotion.Cumulative}, lines)
	}
	o.Promotions = []promotion.Applied{snap("ten", promotion.KindPercent, 1000, promotion.ScopeOrder),
		snap("fixed", promotion.KindFixed, 501, promotion.ScopeLine, "quote", "book")}
	price(&o, nil, map[string]string{})
	return o
}

func reprice(o *Order) {
	for i := range o.Lines {
		l := &o.Lines[i]
		l.NetCents = pricing.LineNet(l.Quantity, l.UnitPriceCents, l.DiscountBP)
	}
}

// financeNets computes the net amounts per VAT rate as finance does, each line rounded.
func financeNets(lines []FinanceLine) map[int]int64 {
	out := map[int]int64{}
	for _, l := range lines {
		out[l.VATRateBP] += pricing.LineNet(l.Quantity/1000, l.UnitPriceCents, l.DiscountBP)
	}
	return out
}

func deliver(n int64) InvoiceRequest {
	return InvoiceRequest{Mode: ModeDelivery, Lines: []DocLine{{LineID: "sweat", Quantity: n}}}
}

// checkBilled verifies that everything was billed exactly once, for the amounts of the order.
func checkBilled(t *testing.T, o Order, sum map[int]int64) {
	t.Helper()
	for _, rt := range o.Totals.Breakdown {
		if sum[rt.RateBP] != rt.BaseCents {
			t.Errorf("rate %d: invoiced %d, sold %d", rt.RateBP, sum[rt.RateBP], rt.BaseCents)
		}
	}
	quantities, discounts := map[string]int64{}, map[string]int64{}
	for _, d := range o.Live() {
		for _, l := range d.Lines {
			quantities[l.LineID] += l.Quantity
			discounts[l.LineID] += l.DiscountCents
		}
	}
	for _, l := range o.Lines {
		if quantities[l.ID] != l.Quantity || l.InvoicedQuantity != l.Quantity || discounts[l.ID] != l.DiscountCents {
			t.Errorf("line %s: %d of %d billed, discount %d of %d", l.ID, quantities[l.ID], l.Quantity, discounts[l.ID], l.DiscountCents)
		}
	}
	if _, err := invoiceDraft(o, InvoiceRequest{Mode: ModeFull}); problem.From(err).Code != "nothing_to_invoice" {
		t.Errorf("billed twice: %v", err)
	}
}

func TestNestedOptionsAreBilledOnce(t *testing.T) {
	full := InvoiceRequest{Mode: ModeFull}
	for name, reqs := range map[string][]InvoiceRequest{
		"full":            {full},
		"parts then full": {deliver(1), deliver(2), deliver(1), full},
		"one by one":      {deliver(1), deliver(1), deliver(1), deliver(1), deliver(1), deliver(1), deliver(1), full},
		"all delivered":   {deliver(3), deliver(4), {Mode: ModeDelivery, Lines: []DocLine{{LineID: "alone", Quantity: 1}}}},
	} {
		for _, deposit := range []int{0, 3000, 10_000} {
			t.Run(fmt.Sprintf("%s/%d", name, deposit), func(t *testing.T) {
				o, sum := nested(), map[int]int64{}
				bill := func(d draft, err error) {
					t.Helper()
					if err != nil {
						t.Fatal(err)
					}
					for r, c := range financeNets(d.lines) {
						if c < 0 {
							t.Errorf("negative invoice %d at %d", c, r)
						}
						sum[r] += c
					}
					issue(&o, d, fmt.Sprint("d", len(o.Documents)))
				}
				if deposit > 0 {
					bill(depositDraft(o, deposit))
				}
				for _, req := range reqs {
					bill(invoiceDraft(o, req))
				}
				checkBilled(t, o, sum)
			})
		}
	}
}

func TestQuoteOfOptionsHasTheOrderTotals(t *testing.T) {
	o := nested()
	d := quoteDraft(o)
	n := financeNets(d.lines)
	for _, rt := range o.Totals.Breakdown {
		if n[rt.RateBP] != rt.BaseCents {
			t.Errorf("rate %d: quoted %d, sold %d", rt.RateBP, n[rt.RateBP], rt.BaseCents)
		}
	}
	for i, parent := range []string{"", "sweat", "sweat", "quote", "sweat", ""} {
		if d.lines[i].ParentID != parent || d.lines[i].Quantity != o.Lines[i].Quantity*1000 {
			t.Errorf("line %d %+v", i, d.lines[i])
		}
	}
	for _, l := range d.lines[len(o.Lines):] {
		if l.Kind != AdjustmentKind || l.ParentID != "" || l.ID != "" {
			t.Errorf("adjustment %+v", l)
		}
	}
}

func TestDeliveryTakesOptionsInProportion(t *testing.T) {
	o := nested()
	for _, id := range []string{"quote", "label"} {
		req := InvoiceRequest{Mode: ModeDelivery, Lines: []DocLine{{LineID: id, Quantity: 1}}}
		if _, err := invoiceDraft(o, req); problem.From(err).Fields["lines[0].line_id"] != "not_found" {
			t.Errorf("%s named: %v", id, err)
		}
	}
	d, err := invoiceDraft(o, deliver(2))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int64{"sweat": 2, "label": 4, "quote": 2, "thread": 4, "book": 6}
	for _, l := range d.doc.Lines {
		if want[l.LineID] != l.Quantity {
			t.Errorf("%s: %d, want %d", l.LineID, l.Quantity, want[l.LineID])
		}
	}
	if len(d.doc.Lines) != len(want) {
		t.Errorf("lines %+v", d.doc.Lines)
	}
}

func TestOptionAddedAfterItsLineWasInvoiced(t *testing.T) {
	o, sum := nested(), map[int]int64{}
	add := func(d draft, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		for r, c := range financeNets(d.lines) {
			sum[r] += c
		}
		issue(&o, d, fmt.Sprint("d", len(o.Documents)))
	}
	add(invoiceDraft(o, deliver(7)))
	o.Lines = append(o.Lines[:5:5], Line{ID: "late", Kind: KindOption, ParentLineID: "quote", PerParent: 1, Quantity: 7, UnitPriceCents: 100, VATRateBP: 2000},
		o.Lines[5])
	o.Promotions = nil // keep the amounts already billed apart
	for i := range o.Lines {
		o.Lines[i].DiscountCents = o.Lines[i].InvoicedDiscountCents
	}
	alone, err := invoiceDraft(o, InvoiceRequest{Mode: ModeDelivery, Lines: []DocLine{{LineID: "alone", Quantity: 1}}})
	if err != nil || len(alone.doc.Lines) != 1 {
		t.Fatalf("another line: %v %+v", err, alone.doc.Lines)
	}
	d, err := invoiceDraft(o, InvoiceRequest{Mode: ModeFull})
	if err != nil || len(d.doc.Lines) != 2 || d.doc.Lines[0].LineID != "late" || d.doc.Lines[0].Quantity != 7 || d.lines[0].ParentID != "" {
		t.Fatalf("late option: %v %+v %+v", err, d.doc.Lines, d.lines)
	}
}

func TestPlainOrdersHaveNoRoundingLine(t *testing.T) {
	o := nested()
	o.Lines = []Line{o.Lines[0], o.Lines[5]}
	for range 7 {
		d, err := invoiceDraft(o, deliver(1))
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range d.lines {
			if l.Description == "Arrondi" {
				t.Fatal("rounding line on an order without options")
			}
		}
		issue(&o, d, "x")
	}
}
