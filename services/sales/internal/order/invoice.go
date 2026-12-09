package order

import (
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/pricing"
)

// invoiceDraft returns a full or delivery invoice: the billed quantities with their discounts,
// minus the deposits invoiced so far, in proportion to the amount billed (all of what is left on
// the invoice that completes the order).
func invoiceDraft(o Order, req InvoiceRequest) (draft, error) {
	if req.Mode != ModeFull && req.Mode != ModeDelivery {
		return draft{}, problem.Validation(map[string]string{"mode": "oneof"})
	}
	billed, err := billing(o, req)
	if err != nil {
		return draft{}, err
	}
	d := draft{doc: Document{Kind: DocInvoice, Mode: req.Mode, Lines: billed}}
	billedNet, leftNet := map[int]int64{}, map[int]int64{}
	done := map[string]int64{}
	for _, dl := range billed {
		l, _ := o.Line(dl.LineID)
		d.lines = append(d.lines, financeLine(l, dl.Quantity))
		done[l.ID] = dl.Quantity
		if !l.Component() {
			billedNet[l.VATRateBP] += pricing.LineNet(dl.Quantity, l.UnitPriceCents, l.DiscountBP) - dl.DiscountCents
		}
	}
	d.lines = append(d.lines, discountLines(o, billed)...)
	final := true
	for _, l := range o.Lines {
		if l.Component() {
			continue
		}
		rem := l.Quantity - l.InvoicedQuantity
		leftNet[l.VATRateBP] += pricing.LineNet(rem, l.UnitPriceCents, l.DiscountBP) - max(0, l.DiscountCents-l.InvoicedDiscountCents)
		if done[l.ID] < rem {
			final = false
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
		if !final {
			take = pricing.Prorate(dep, billedNet[r], leftNet[r])
		}
		if take = min(take, billedNet[r], dep); take > 0 {
			d.lines = append(d.lines, adjustment(label, r, take))
			d.doc.Deposits = append(d.doc.Deposits, RateAmount{RateBP: r, Cents: take})
		}
	}
	return d, nil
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
