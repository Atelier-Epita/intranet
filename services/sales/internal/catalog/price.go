package catalog

import (
	"fmt"
	"slices"

	"github.com/Atelier-Epita/intranet/services/sales/internal/pricing"
)

// Modes of a price rule.
const (
	// PriceFixed is a typed price: the one of the article, or Value on a variant.
	PriceFixed = "fixed"
	// PriceAmount and PricePercent add Value (cents, basis points) to the full cost.
	PriceAmount  = "amount"
	PricePercent = "percent"
	// PriceInherit follows the categories on an article, and the article on a variant.
	PriceInherit = "inherit"
)

// MaxMarkupBP bounds a percentage added to a cost (10 000 %).
const MaxMarkupBP = 1_000_000

// PriceRule tells how a sale price, excluding VAT, is set.
type PriceRule struct {
	Mode  string `bson:"mode" json:"mode"`
	Value int64  `bson:"value" json:"value"`
}

// computed reports whether the price comes from the cost.
func (r PriceRule) computed() bool { return r.Mode == PriceAmount || r.Mode == PricePercent }

// price applies r to a full cost; false when r is not computed or the cost is unknown.
func (r PriceRule) price(cost *int64) (int64, bool) {
	switch {
	case cost == nil || !r.computed():
		return 0, false
	case r.Mode == PriceAmount:
		return *cost + r.Value, true
	}
	return *cost + pricing.Percent(*cost, r.Value), true
}

// check returns why r cannot be used, "" when it can: a field ("mode", "value") and a code.
func (r PriceRule) check(modes ...string) (field, code string) {
	limit := int64(MaxPriceCents)
	if r.Mode == PricePercent {
		limit = MaxMarkupBP
	}
	switch {
	case !slices.Contains(modes, r.Mode):
		return "mode", "oneof"
	case r.Value < 0 || r.Value > limit:
		return "value", "range"
	}
	return "", ""
}

// fullCost adds to a supplier price the VAT that cannot be recovered. An association under the
// "franchise en base" (art. 293 B of the CGI) deducts none, so the tax is part of what it pays.
func fullCost(cost *int64, vatBP int) *int64 {
	if cost == nil {
		return nil
	}
	return new(*cost + pricing.Percent(*cost, int64(vatBP)))
}

// reprice computes the costs and prices of p and of its variants, inherited being the rule of its
// categories. Where the cost is unknown, the stored price of the article applies.
func (p *Product) reprice(inherited PriceRule) {
	if p.Pricing.Mode == "" {
		p.Pricing = PriceRule{Mode: PriceFixed}
	}
	rule := p.Pricing
	if rule.Mode == PriceInherit {
		rule = inherited
	}
	p.FullCostCents = fullCost(p.CostCents, p.CostVATRateBP)
	price, known := rule.price(p.FullCostCents)
	if known {
		p.PriceCents = price
	}
	vs := slices.Clone(p.Variants)
	lowest, found := int64(0), false
	for i := range vs {
		v := &vs[i]
		if v.Pricing.Mode == "" {
			v.Pricing = PriceRule{Mode: PriceInherit}
		}
		v.FullCostCents = p.FullCostCents
		if v.CostCents != nil {
			v.FullCostCents = fullCost(v.CostCents, p.CostVATRateBP)
		}
		own := v.Pricing
		if own.Mode == PriceInherit {
			own = rule
		}
		v.PriceCents = p.PriceCents
		if c, ok := own.price(v.FullCostCents); ok {
			v.PriceCents = c
		} else if v.Pricing.Mode == PriceFixed {
			v.PriceCents = v.Pricing.Value
		}
		if v.Active && (!found || v.PriceCents < lowest) {
			lowest, found = v.PriceCents, true
		}
	}
	p.Variants = vs
	// Only the variants have a cost: the article shows its lowest price.
	if rule.computed() && !known && found {
		p.PriceCents = lowest
	}
}

// validatePrices checks the rules, the costs they need and the resulting prices of p, already
// repriced with the rule of its categories.
func validatePrices(p Product, inherited PriceRule, f map[string]string) {
	if field, code := p.Pricing.check(PriceFixed, PriceAmount, PricePercent, PriceInherit); code != "" {
		f["pricing."+field] = code
	}
	rule := p.Pricing
	if rule.Mode == PriceInherit {
		if rule = inherited; !rule.computed() {
			f["pricing.mode"] = "no_category_pricing"
		}
	}
	if rule.computed() && p.CostCents == nil && len(p.Variants) == 0 {
		f["cost_cents"] = "cost_required"
	}
	if p.PriceCents < 0 || p.PriceCents > MaxPriceCents {
		f["price_cents"] = "range"
	}
	for i, v := range p.Variants {
		at := fmt.Sprintf("variants[%d].", i)
		if field, code := v.Pricing.check(PriceInherit, PriceFixed, PriceAmount, PricePercent); code != "" {
			f[at+"pricing."+field] = code
		}
		if v.CostCents != nil && (*v.CostCents < 0 || *v.CostCents > MaxPriceCents) {
			f[at+"cost_cents"] = "range"
		}
		computed := v.Pricing.computed() || v.Pricing.Mode == PriceInherit && rule.computed()
		if computed && v.FullCostCents == nil {
			f[at+"cost_cents"] = "cost_required"
		}
		if v.PriceCents < 0 || v.PriceCents > MaxPriceCents {
			f[at+"pricing.value"] = "range"
		}
	}
}
