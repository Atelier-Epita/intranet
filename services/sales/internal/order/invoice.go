package order

import (
	"slices"
	"strings"

	"github.com/Atelier-Epita/intranet/services/sales/internal/pricing"
)

// invoiceDraft returns a full or delivery invoice: the billed quantities with their discounts,
// minus the deposits invoiced so far, in proportion to the amount billed (all of what is left on
// the invoice that completes a VAT rate).
func invoiceDraft(o Order, req InvoiceRequest) (draft, error) {
	billed, err := billing(o, req)
	if err != nil {
		return draft{}, err
	}
	d := draft{doc: Document{Kind: DocInvoice, Mode: req.Mode, Lines: billed}}
	billedNet, leftNet := map[int]int64{}, map[int]int64{}
	done := map[string]int64{}
	for _, dl := range billed {
		l, _ := o.Line(dl.LineID)
		done[l.ID] = dl.Quantity
		if !l.Component() {
			billedNet[l.VATRateBP] += pricing.LineNet(dl.Quantity, l.UnitPriceCents, l.DiscountBP) - dl.DiscountCents
		}
	}
	d.lines = append(financeLines(o, billed), discountLines(o, billed)...)
	d.lines = append(d.lines, roundingLines(o, billed, billedNet)...)
	final := map[int]bool{} // the rates with nothing left to bill after this invoice
	for _, r := range pricing.Rates {
		final[r] = true
	}
	for _, l := range o.Lines {
		if l.Component() {
			continue
		}
		leftNet[l.VATRateBP] += o.leftNet(l) - max(0, l.DiscountCents-l.InvoicedDiscountCents)
		if done[l.ID] < l.left() {
			final[l.VATRateBP] = false
		}
	}
	left := depositsLeft(o)
	label := "Déduction des acomptes versés"
	if nums := depositNumbers(o); nums != "" {
		label += " (" + nums + ")"
	}
	for _, r := range pricing.Rates {
		dep := left[r]
		if dep <= 0 || billedNet[r] <= 0 {
			continue
		}
		take := dep
		if !final[r] {
			take = pricing.Prorate(dep, billedNet[r], leftNet[r])
		}
		if take = min(take, billedNet[r], dep); take > 0 {
			d.lines = append(d.lines, adjustment(label, r, take))
			d.doc.Deposits = append(d.doc.Deposits, RateAmount{RateBP: r, Cents: take})
		}
	}
	return d, nil
}

// leftNet returns the net amount of l, before promotions, not invoiced yet. On an order with options
// it is what its invoices left of the amount sold, their rounding included. Other orders keep the
// rounding they always had.
func (o Order) leftNet(l Line) int64 {
	net := func(q int64) int64 { return pricing.LineNet(q, l.UnitPriceCents, l.DiscountBP) }
	left := net(l.left())
	if l.DiscountBP == 0 || !slices.ContainsFunc(o.Lines, Line.Option) {
		return left
	}
	var sum, quantity int64
	for _, d := range o.Live() {
		for _, x := range d.Lines {
			if d.Kind == DocInvoice && x.LineID == l.ID {
				sum, quantity = sum+net(x.Quantity), quantity+x.Quantity
			}
		}
	}
	if quantity != l.InvoicedQuantity {
		return left
	}
	return net(l.Quantity) - sum
}

// roundingLines corrects, on the invoice completing a line, the cents lost or gained by rounding
// its discount on each partial invoice, so that the invoices add up to the order. nets, the amounts
// billed per VAT rate, is updated.
func roundingLines(o Order, billed []DocLine, nets map[int]int64) []FinanceLine {
	drift := map[int]int64{}
	for _, dl := range billed {
		if l, _ := o.Line(dl.LineID); !l.Component() && dl.Quantity == l.left() {
			drift[l.VATRateBP] += o.leftNet(l) - pricing.LineNet(dl.Quantity, l.UnitPriceCents, l.DiscountBP)
		}
	}
	var out []FinanceLine
	for _, r := range pricing.Rates {
		c := drift[r]
		switch {
		case c == 0 || nets[r]+c < 0:
			continue
		case c > 0:
			out = append(out, FinanceLine{Description: "Arrondi", Quantity: 1000, UnitPriceCents: c, VATRateBP: r})
		default:
			out = append(out, adjustment("Arrondi", r, -c))
		}
		nets[r] += c
	}
	return out
}

func depositNumbers(o Order) string {
	var nums []string
	for _, d := range o.Live() {
		if d.Kind == DocInvoice && d.Mode == ModeDeposit && d.Number != "" {
			nums = append(nums, d.Number)
		}
	}
	return strings.Join(nums, ", ")
}

// bill adds (sign 1) or removes (sign -1) the quantities and discounts of billed to the lines.
func bill(o *Order, billed []DocLine, sign int64) {
	for _, dl := range billed {
		for i := range o.Lines {
			if l := &o.Lines[i]; l.ID == dl.LineID {
				l.InvoicedQuantity = max(0, l.InvoicedQuantity+sign*dl.Quantity)
				l.InvoicedDiscountCents = max(0, l.InvoicedDiscountCents+sign*dl.DiscountCents)
			}
		}
	}
}

// remainder returns the doc lines billing everything not yet invoiced (quote conversion).
func remainder(o Order) []DocLine {
	var out []DocLine
	for _, l := range o.Lines {
		if q := l.Quantity - l.InvoicedQuantity; q > 0 {
			out = append(out, DocLine{LineID: l.ID, Quantity: q, DiscountCents: max(0, l.DiscountCents-l.InvoicedDiscountCents)})
		}
	}
	return out
}
