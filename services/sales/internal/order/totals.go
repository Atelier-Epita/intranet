package order

import (
	"github.com/Atelier-Epita/intranet/services/sales/internal/pricing"
	"github.com/Atelier-Epita/intranet/services/sales/internal/promotion"
)

// bases returns the priced lines of o (component lines are part of their bundle price).
func bases(o *Order) []pricing.Base {
	var out []pricing.Base
	for _, l := range o.Lines {
		if !l.Component() {
			out = append(out, pricing.Base{LineID: l.ID, NetCents: l.NetCents, VATRateBP: l.VATRateBP,
				ProductID: l.ProductID, CategoryID: l.CategoryID})
		}
	}
	return out
}

// price checks the promotions of o, allocates their discounts to its lines and computes its
// totals. Errors go to f.
func price(o *Order, f map[string]string) {
	bs := bases(o)
	var goods int64
	for _, b := range bs {
		goods += b.NetCents
	}
	promotion.Check(o.Promotions, goods, f)
	discounts := promotion.Apply(bs, o.Promotions)
	for i := range o.Lines {
		o.Lines[i].DiscountCents = discounts[o.Lines[i].ID]
	}
	o.Totals = pricing.Compute(bs, discounts)
}
