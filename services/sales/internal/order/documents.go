package order

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/pricing"
	"github.com/Atelier-Epita/intranet/services/sales/internal/promotion"
)

// InvoiceRequest describes an invoice to generate: the whole remainder (full), a percentage of
// the order (deposit, before any other invoice) or chosen quantities of lines (delivery).
type InvoiceRequest struct {
	Mode        string    `json:"mode"`
	DepositBP   int       `json:"deposit_bp"`
	Lines       []DocLine `json:"lines"`
	ServiceDate string    `json:"service_date"`
	Notes       string    `json:"notes"`
}

// draft is a document computed from an order, before it is sent to finance.
type draft struct {
	doc   Document
	lines []FinanceLine
}

func describe(l Line) string {
	d := l.Description
	if l.Details != "" {
		d += " — " + l.Details
	}
	if l.Component() {
		d = "• " + d
	}
	if l.Sourcing == SourcingCustomerSupplied {
		d += " (fourni par le client)"
	}
	return d
}

func financeLine(l Line, quantity int64) FinanceLine {
	return FinanceLine{Description: describe(l), Quantity: quantity * 1000, Unit: l.Unit, UnitPriceCents: l.UnitPriceCents,
		VATRateBP: l.VATRateBP, DiscountBP: l.DiscountBP}
}

func adjustment(desc string, rate int, cents int64) FinanceLine {
	return FinanceLine{Kind: AdjustmentKind, Description: desc, Quantity: -1000, UnitPriceCents: cents, VATRateBP: rate}
}

func promoLabel(a promotion.Applied) string {
	if a.Code != "" {
		return "Remise « " + a.Name + " » (" + a.Code + ")"
	}
	return "Remise « " + a.Name + " »"
}

// discountLines returns one adjustment line per promotion and VAT rate for the billed lines.
// The discount billed on a line is split between the promotions in proportion to their share.
func discountLines(o Order, billed []DocLine) []FinanceLine {
	type key struct{ promo, rate int }
	sums := map[key]int64{}
	for _, dl := range billed {
		l, ok := o.Line(dl.LineID)
		if !ok || dl.DiscountCents == 0 {
			continue
		}
		weights := make([]int64, len(o.Promotions))
		for i, a := range o.Promotions {
			weights[i] = a.Allocated(l.ID)
		}
		for i, c := range pricing.Allocate(dl.DiscountCents, weights) {
			sums[key{i, l.VATRateBP}] += c
		}
	}
	var out []FinanceLine
	for i, a := range o.Promotions {
		for _, r := range pricing.Rates {
			if c := sums[key{i, r}]; c > 0 {
				out = append(out, adjustment(promoLabel(a), r, c))
			}
		}
	}
	return out
}

// quoteDraft returns the quote of the whole order.
func quoteDraft(o Order) draft {
	d := draft{doc: Document{Kind: DocQuote}}
	var billed []DocLine
	for _, l := range o.Lines {
		d.lines = append(d.lines, financeLine(l, l.Quantity))
		billed = append(billed, DocLine{LineID: l.ID, Quantity: l.Quantity, DiscountCents: l.DiscountCents})
	}
	d.lines = append(d.lines, discountLines(o, billed)...)
	return d
}

// depositsLeft returns, per VAT rate, the deposits invoiced and not yet deducted.
func depositsLeft(o Order) map[int]int64 {
	left := map[int]int64{}
	for _, d := range o.Live() {
		if d.Kind != DocInvoice {
			continue
		}
		for _, ra := range d.Deposits {
			if d.Mode == ModeDeposit {
				left[ra.RateBP] += ra.Cents
			} else {
				left[ra.RateBP] -= ra.Cents
			}
		}
	}
	return left
}

func (o Order) depositBP() int {
	bp := 0
	for _, d := range o.Live() {
		if d.Kind == DocInvoice && d.Mode == ModeDeposit {
			bp += d.DepositBP
		}
	}
	return bp
}

func invoiceable(o Order) error {
	switch {
	case o.Status == StatusDraft:
		return problem.Conflict("order_not_confirmed", "confirm the order before invoicing it")
	case !o.Editable():
		return problem.Conflict("order_locked", "closed or cancelled orders cannot be invoiced")
	case o.CustomerID == "":
		return problem.Validation(map[string]string{"customer_id": "required"})
	}
	return nil
}

// depositDraft returns a deposit invoice of bp of the order net amount, split per VAT rate.
func depositDraft(o Order, bp int) (draft, error) {
	switch {
	case bp <= 0 || o.depositBP()+bp > pricing.FullBP:
		return draft{}, problem.Validation(map[string]string{"deposit_bp": "range"})
	case slices.ContainsFunc(o.Live(), func(d Document) bool { return d.Kind == DocInvoice && d.Mode != ModeDeposit }):
		return draft{}, problem.Conflict("deposit_after_invoice", "deposits come before the other invoices")
	}
	d := draft{doc: Document{Kind: DocInvoice, Mode: ModeDeposit, DepositBP: bp}}
	pct := strings.TrimSuffix(strings.TrimRight(fmt.Sprintf("%d,%02d", bp/100, bp%100), "0"), ",")
	for _, rt := range o.Totals.Breakdown {
		amount := pricing.Percent(rt.BaseCents, int64(bp))
		if amount <= 0 {
			continue
		}
		desc := "Acompte de " + pct + " % sur la commande " + o.Number
		if len(o.Totals.Breakdown) > 1 {
			desc += " (TVA " + strconv.FormatFloat(float64(rt.RateBP)/100, 'f', -1, 64) + " %)"
		}
		d.lines = append(d.lines, FinanceLine{Description: desc, Quantity: 1000, UnitPriceCents: amount, VATRateBP: rt.RateBP})
		d.doc.Deposits = append(d.doc.Deposits, RateAmount{RateBP: rt.RateBP, Cents: amount})
	}
	if len(d.lines) == 0 {
		return d, problem.Conflict("nothing_to_invoice", "the order has no amount to invoice")
	}
	return d, nil
}

// billing returns the quantities billed by an invoice: the whole remainder, or the requested
// quantities of top-level lines. Component lines follow their bundle line.
func billing(o Order, req InvoiceRequest) ([]DocLine, error) {
	want := map[string]int64{}
	if req.Mode == ModeDelivery {
		f := map[string]string{}
		for i, dl := range req.Lines {
			l, ok := o.Line(dl.LineID)
			key := "lines[" + strconv.Itoa(i) + "]"
			switch {
			case !ok || l.Component():
				f[key+".line_id"] = "not_found"
			case dl.Quantity <= 0 || dl.Quantity > l.Quantity-l.InvoicedQuantity:
				f[key+".quantity"] = "range"
			case want[l.ID] > 0:
				f[key+".line_id"] = "duplicate"
			}
			want[dl.LineID] = dl.Quantity
		}
		if len(f) > 0 {
			return nil, problem.Validation(f)
		}
	}
	var out []DocLine
	for _, l := range o.Lines {
		if l.Component() {
			continue
		}
		q := l.Quantity - l.InvoicedQuantity
		if req.Mode == ModeDelivery {
			q = want[l.ID]
		}
		if q <= 0 {
			continue
		}
		left := max(0, l.DiscountCents-l.InvoicedDiscountCents)
		disc := left
		if rem := l.Quantity - l.InvoicedQuantity; q < rem {
			disc = pricing.Prorate(left, q, rem)
		}
		out = append(out, DocLine{LineID: l.ID, Quantity: q, DiscountCents: disc})
		for _, c := range o.Lines {
			if c.ParentLineID == l.ID {
				out = append(out, DocLine{LineID: c.ID, Quantity: q * c.PerParent})
			}
		}
	}
	if len(out) == 0 {
		return nil, problem.Conflict("nothing_to_invoice", "every line of the order is already invoiced")
	}
	return out, nil
}

// operationCategory tells finance whether the order sells goods, services or both.
func operationCategory(o Order) string {
	goods, services := false, false
	for _, l := range o.Lines {
		if l.Sourcing == SourcingResold {
			goods = true
		} else {
			services = true
		}
	}
	switch {
	case goods && services:
		return "mixed"
	case goods:
		return "goods"
	}
	return "services"
}
