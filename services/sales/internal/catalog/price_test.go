package catalog

import (
	"testing"
)

// sweat costs 9.78 € and its XXXL 10.07 €, with 20 % of VAT that is not recovered.
func sweat(rule PriceRule) Product {
	return Product{PriceCents: 1500, Pricing: rule, CostCents: new(int64(978)), CostVATRateBP: 2000, Variants: []Variant{
		{SKU: "L", Active: true}, {SKU: "XXXL", CostCents: new(int64(1007)), Active: true},
	}}
}

func TestReprice(t *testing.T) {
	for name, tc := range map[string]struct {
		rule, inherited PriceRule
		price, l, xxxl  int64
	}{
		"fixed":                   {PriceRule{}, PriceRule{Mode: PricePercent, Value: 5000}, 1500, 1500, 1500},
		"amount":                  {PriceRule{Mode: PriceAmount, Value: 500}, PriceRule{}, 1674, 1674, 1708},
		"percent":                 {PriceRule{Mode: PricePercent, Value: 5000}, PriceRule{}, 1761, 1761, 1812},
		"category":                {PriceRule{Mode: PriceInherit}, PriceRule{Mode: PriceAmount, Value: 100}, 1274, 1274, 1308},
		"category without a rule": {PriceRule{Mode: PriceInherit}, PriceRule{}, 1500, 1500, 1500},
	} {
		p := sweat(tc.rule)
		p.reprice(tc.inherited)
		if p.PriceCents != tc.price || p.Variants[0].PriceCents != tc.l || p.Variants[1].PriceCents != tc.xxxl {
			t.Errorf("%s: %d, L %d, XXXL %d", name, p.PriceCents, p.Variants[0].PriceCents, p.Variants[1].PriceCents)
		}
		if *p.FullCostCents != 1174 || *p.Variants[1].FullCostCents != 1208 {
			t.Errorf("%s: full costs %d, %d", name, *p.FullCostCents, *p.Variants[1].FullCostCents)
		}
	}

	p := sweat(PriceRule{Mode: PricePercent, Value: 5000})
	p.CostVATRateBP = 0
	p.Variants[0].Pricing = PriceRule{Mode: PriceFixed, Value: 1990}
	p.Variants[1].Pricing = PriceRule{Mode: PriceAmount, Value: 1000}
	p.reprice(PriceRule{})
	if p.Variants[0].PriceCents != 1990 || p.Variants[1].PriceCents != 2007 {
		t.Fatalf("overrides: %+v", p.Variants)
	}

	p = sweat(PriceRule{Mode: PriceAmount, Value: 0})
	p.CostCents, p.Variants[0].Active, p.Variants[0].CostCents = nil, false, new(int64(1))
	p.reprice(PriceRule{})
	if p.PriceCents != 1208 {
		t.Fatalf("lowest price of the variants on sale: %d", p.PriceCents)
	}
}

func TestValidatePrices(t *testing.T) {
	check := func(p Product, inherited PriceRule, want map[string]string) {
		t.Helper()
		p.reprice(inherited)
		f := map[string]string{}
		validatePrices(p, inherited, f)
		if len(f) != len(want) {
			t.Errorf("errors %v, want %v", f, want)
		}
		for k, v := range want {
			if f[k] != v {
				t.Errorf("%s = %q, want %q", k, f[k], v)
			}
		}
	}
	check(sweat(PriceRule{Mode: PricePercent, Value: 5000}), PriceRule{}, nil)
	check(sweat(PriceRule{Mode: PriceInherit}), PriceRule{Mode: PriceFixed}, map[string]string{"pricing.mode": "no_category_pricing"})
	check(sweat(PriceRule{Mode: "x"}), PriceRule{}, map[string]string{"pricing.mode": "oneof"})
	check(sweat(PriceRule{Mode: PricePercent, Value: -1}), PriceRule{}, map[string]string{"pricing.value": "range"})
	check(sweat(PriceRule{Mode: PricePercent, Value: MaxMarkupBP + 1}), PriceRule{}, map[string]string{"pricing.value": "range"})
	check(Product{Pricing: PriceRule{Mode: PriceAmount}}, PriceRule{}, map[string]string{"cost_cents": "cost_required"})

	p := sweat(PriceRule{Mode: PriceAmount, Value: 100})
	p.CostCents = nil
	check(p, PriceRule{}, map[string]string{"variants[0].cost_cents": "cost_required"})
	p.Variants[0].Pricing = PriceRule{Mode: PriceFixed, Value: 1500}
	check(p, PriceRule{}, nil)
	p.Variants[0].Pricing.Value, p.Variants[1].Pricing.Mode, p.Variants[1].CostCents = MaxPriceCents+1, "x", new(int64(-1))
	check(p, PriceRule{}, map[string]string{"variants[0].pricing.value": "range", "variants[1].pricing.mode": "oneof",
		"variants[1].cost_cents": "range"})
	check(Product{PriceCents: -1}, PriceRule{}, map[string]string{"price_cents": "range"})
}

func TestWebURL(t *testing.T) {
	for s, want := range map[string]bool{"https://shop.example/p?id=1": true, "http://a.b": true, "javascript:alert(1)": false,
		"shop.example": false, "https://": false, "ftp://a.b": false, "https://a b": false} {
		if webURL(s) != want {
			t.Errorf("%s: %v", s, !want)
		}
	}
}

func TestOwnOptions(t *testing.T) {
	p := polo()
	p.AttributeOptions = map[string][]string{"size": {"S", "M", "4XL"}, "weight": {"x"}}
	p.Variants = append(p.Variants, Variant{SKU: "POLO-4XL", Values: map[string]string{"size": "4XL"}})
	if f := fields(func(f map[string]string) { validateWithSchema(p, clothing, f) }); len(f) > 0 {
		t.Fatalf("own choice refused: %v", f)
	}
	p.AttributeOptions["size"] = []string{"S", "M"}
	if f := fields(func(f map[string]string) { validateWithSchema(p, clothing, f) }); f["variants[2].values.size"] != "oneof" {
		t.Fatalf("removed choice accepted: %v", f)
	}
	p.AttributeOptions["size"] = make([]string, MaxOptions+1)
	if f := fields(func(f map[string]string) { validateWithSchema(p, clothing, f) }); f["attribute_options.size"] != "max" {
		t.Fatalf("limit: %v", f)
	}
}
