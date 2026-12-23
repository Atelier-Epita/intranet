package order

import (
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/pricing"
	"github.com/Atelier-Epita/intranet/services/sales/internal/promotion"
)

// bases returns the priced lines of o (options have a price, components are part of their bundle).
func bases(o *Order, tree catalog.Tree) []pricing.Base {
	var out []pricing.Base
	for _, l := range o.Lines {
		if !l.Component() {
			out = append(out, pricing.Base{LineID: l.ID, NetCents: l.NetCents, VATRateBP: l.VATRateBP,
				ProductID: l.ProductID, CategoryIDs: categories(l, tree)})
		}
	}
	return out
}

// categories returns the category of l and its ancestors in tree.
func categories(l Line, tree catalog.Tree) []string {
	if l.CategoryID == "" {
		return nil
	}
	out := []string{l.CategoryID}
	for _, c := range tree.Path(l.CategoryID) {
		if c.ID != l.CategoryID {
			out = append(out, c.ID)
		}
	}
	return out
}

// price checks the promotions of o, allocates their discounts to its lines and computes its
// totals. A category covers its descendants in tree, the live one: promotions keep their terms, lines
// follow the catalogue. Errors go to f.
func price(o *Order, tree catalog.Tree, f map[string]string) {
	bs := bases(o, tree)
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
