package catalog

import (
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

var clothing = Schema{
	{Key: "size", Label: "Taille", Type: AttrEnum, Required: true, Options: []string{"S", "M", "L"}},
	{Key: "colour", Label: "Couleur", Type: AttrEnum, Options: []string{"navy", "black"}},
	{Key: "weight", Label: "Grammage", Type: AttrNumber},
	{Key: "organic", Label: "Bio", Type: AttrBool},
	{Key: "since", Label: "Depuis", Type: AttrDate},
	{Key: "note", Label: "Note", Type: AttrText},
}

func fields(fn func(f map[string]string)) map[string]string {
	f := map[string]string{}
	fn(f)
	return f
}

func TestSchema(t *testing.T) {
	if f := fields(func(f map[string]string) { validateSchema(normalizeSchema(clothing), f) }); len(f) > 0 {
		t.Fatalf("valid schema rejected: %v", f)
	}
	bad := Schema{
		{Key: "Size", Label: "x", Type: AttrText}, {Key: "a", Label: "", Type: "colour"}, {Key: "a", Label: "x", Type: AttrEnum},
		{Key: "b", Label: "x", Type: AttrEnum, Options: []string{strings.Repeat("o", MaxLabel+1)}},
	}
	f := fields(func(f map[string]string) { validateSchema(bad, f) })
	for _, k := range []string{"attributes[0].key", "attributes[1].label", "attributes[1].type", "attributes[2].key", "attributes[2].options", "attributes[3].options"} {
		if f[k] == "" {
			t.Errorf("%s not reported: %v", k, f)
		}
	}
	n := normalizeSchema(Schema{{Key: " k ", Label: " L ", Type: AttrText, Options: []string{"x"}},
		{Key: "e", Label: "E", Type: AttrEnum, Options: []string{" a", "a", "", "b"}}})
	if n[0].Key != "k" || n[0].Label != "L" || n[0].Options != nil || len(n[1].Options) != 2 {
		t.Fatalf("normalize: %+v", n)
	}
	if _, ok := clothing.Get("missing"); ok {
		t.Fatal("unknown key found")
	}
}

func TestValues(t *testing.T) {
	ok := map[string]string{"size": "M", "colour": "navy", "weight": "180.5", "organic": "true", "since": "2026-01-31", "note": "x"}
	if f := fields(func(f map[string]string) { clothing.ValidateValues(ok, true, "", f) }); len(f) > 0 {
		t.Fatalf("valid values rejected: %v", f)
	}
	bad := map[string]string{"size": "XXL", "weight": "lourd", "organic": "oui", "since": "31/01/2026", "x": "1", "note": strings.Repeat("a", MaxValue+1)}
	f := fields(func(f map[string]string) { clothing.ValidateValues(bad, true, "v.", f) })
	want := map[string]string{"v.size": "oneof", "v.weight": "number", "v.organic": "bool", "v.since": "date", "v.x": "unknown", "v.note": "max"}
	for k, v := range want {
		if f[k] != v {
			t.Errorf("%s = %q, want %q", k, f[k], v)
		}
	}
	if f := fields(func(f map[string]string) { clothing.ValidateValues(map[string]string{}, true, "", f) }); f["size"] != "required" {
		t.Fatalf("required attribute not enforced: %v", f)
	}
	if f := fields(func(f map[string]string) { clothing.ValidateValues(map[string]string{}, false, "", f) }); len(f) > 0 {
		t.Fatalf("incomplete values rejected: %v", f)
	}
	raw := map[string]string{"b": " "}
	raw[" a "] = " 1 "
	if c := cleanValues(raw); len(c) != 1 || c["a"] != "1" {
		t.Fatalf("clean: %v", c)
	}
}

func polo() Product {
	return Product{
		ID: ids.New(), SKU: "POLO", Name: "Polo brodé", Kind: KindGood, Unit: "pce", PriceCents: 2500, VATRateBP: 2000,
		Attributes: map[string]string{"weight": "180"}, VariantAxes: []string{"size"},
		Variants: []Variant{{SKU: "POLO-S", Values: map[string]string{"size": "S"}, Active: true},
			{SKU: "POLO-M", Values: map[string]string{"size": "M"}, Pricing: PriceRule{Mode: PriceFixed, Value: 2600}, Active: true}},
		Tasks: []TaskTemplate{{Name: "Digitaliser le dos", Mode: TaskPerOrder}, {Name: "Broder", Mode: TaskPerUnit}},
	}
}

func TestProductFields(t *testing.T) {
	if f := fields(func(f map[string]string) { validateFields(polo(), f); validateWithSchema(polo(), clothing, f) }); len(f) > 0 {
		t.Fatalf("valid product rejected: %v", f)
	}
	neg := int64(-1)
	p := Product{ID: ids.New(), SKU: "bad sku", Kind: "x", Unit: strings.Repeat("u", 17), PriceCents: -1, VATRateBP: 1900,
		CostCents: &neg, CategoryID: "nope", SupplierRef: "r", Description: strings.Repeat("d", MaxDescription+1),
		Tasks: []TaskTemplate{{Name: "a", Mode: "x"}, {Name: "A", Mode: TaskPerUnit}, {Mode: TaskPerUnit, Description: strings.Repeat("d", MaxDescription+1)}}}
	f := fields(func(f map[string]string) { validateFields(p, f); validatePrices(p, PriceRule{}, f) })
	for _, k := range []string{"sku", "name", "kind", "unit", "price_cents", "vat_rate_bp", "cost_cents", "category_id",
		"supplier_ref", "description", "tasks[0].mode", "tasks[1].name", "tasks[2].name", "tasks[2].description"} {
		if f[k] == "" {
			t.Errorf("%s not reported: %v", k, f)
		}
	}
	p = polo()
	p.Tasks = make([]TaskTemplate, MaxTasks+1)
	p.SupplierID, p.SupplierRef = ids.New(), strings.Repeat("r", MaxRef+1)
	if f := fields(func(f map[string]string) { validateFields(p, f) }); f["tasks"] != "max" || f["supplier_ref"] != "max" {
		t.Fatalf("limits: %v", f)
	}
}

func TestVariants(t *testing.T) {
	p := polo()
	p.Attributes["size"] = "M"
	p.VariantAxes = []string{"size", "size", "missing", "colour"}
	f := fields(func(f map[string]string) { validateWithSchema(p, clothing, f) })
	if f["variant_axes"] != "max" {
		t.Fatalf("axes limit: %v", f)
	}
	p.VariantAxes = []string{"size", "size", "missing"}
	f = fields(func(f map[string]string) { validateWithSchema(p, clothing, f) })
	if f["variant_axes[1]"] == "" || f["variant_axes[2]"] == "" || f["attributes.size"] != "variant_axis" {
		t.Fatalf("axes: %v", f)
	}
	p = polo()
	p.Variants = append(p.Variants,
		Variant{SKU: "POLO", Values: map[string]string{"size": "L"}},
		Variant{SKU: "POLO-X", Values: map[string]string{"size": "S"}},
		Variant{SKU: "x y", Values: map[string]string{"colour": "navy"}, InventoryItemID: "bad"})
	f = fields(func(f map[string]string) { validateWithSchema(p, clothing, f) })
	want := map[string]string{
		"variants[2].sku": "duplicate", "variants[3].values": "duplicate", "variants[4].sku": "format",
		"variants[4].inventory_item_id": "format",
		"variants[4].values.colour":     "not_an_axis", "variants[4].values.size": "required",
	}
	for k, v := range want {
		if f[k] != v {
			t.Errorf("%s = %q, want %q (%v)", k, f[k], v, f)
		}
	}
	p = polo()
	p.VariantAxes = nil
	if f := fields(func(f map[string]string) { validateWithSchema(p, clothing, f) }); f["variants"] != "requires_axes" {
		t.Fatalf("variants without axes: %v", f)
	}
	p.Variants = make([]Variant, MaxVariants+1)
	p.VariantAxes = []string{"size"}
	if f := fields(func(f map[string]string) { validateWithSchema(p, clothing, f) }); f["variants"] != "max" {
		t.Fatalf("variants limit: %v", f)
	}
}

func TestComponentsShape(t *testing.T) {
	p := polo()
	other := ids.New()
	p.Components = []Component{{ProductID: other, Quantity: 1}, {ProductID: other, Quantity: 0}, {ProductID: p.ID, Quantity: 1}, {ProductID: "x", Quantity: 1}}
	f := fields(func(f map[string]string) { validateComponentsShape(p, f) })
	want := map[string]string{"components": "bundle_with_variants", "components[1].product_id": "duplicate",
		"components[1].quantity": "range", "components[2].product_id": "self", "components[3].product_id": "format"}
	for k, v := range want {
		if f[k] != v {
			t.Errorf("%s = %q, want %q", k, f[k], v)
		}
	}
	p.Components = make([]Component, MaxComponents+1)
	if f := fields(func(f map[string]string) { validateComponentsShape(p, f) }); f["components"] != "max" {
		t.Fatalf("components limit: %v", f)
	}
}

func TestNormalizeAndInput(t *testing.T) {
	in := normalizeProduct(ProductInput{
		SKU: " polo-1 ", Name: " Polo ", Attributes: map[string]string{"a": " "}, VariantAxes: []string{" size "},
		Variants:   []Variant{{SKU: " polo-1-s ", Values: map[string]string{"size": " S "}}},
		Components: []Component{{ProductID: " id ", VariantSKU: " v "}}, Tasks: []TaskTemplate{{Name: " T ", Mode: " per_unit "}},
	})
	if in.SKU != "POLO-1" || in.Name != "Polo" || len(in.Attributes) != 0 || in.VariantAxes[0] != "size" ||
		in.Variants[0].SKU != "POLO-1-S" || in.Variants[0].Values["size"] != "S" || in.Components[0].VariantSKU != "V" ||
		in.Tasks[0].Mode != TaskPerUnit {
		t.Fatalf("normalize: %+v", in)
	}
	p := polo()
	var q Product
	q.apply(p.Input())
	if q.SKU != p.SKU || len(q.Variants) != 2 || q.Tasks[1].Name != "Broder" {
		t.Fatalf("input round trip: %+v", q)
	}
	if keys := p.skuKeys(); len(keys) != 3 || keys[2] != "POLO-M" {
		t.Fatalf("sku keys: %v", keys)
	}
	if v, ok := p.Variant("POLO-M"); !ok || v.Pricing.Value != 2600 {
		t.Fatal("variant lookup")
	}
	if _, ok := p.Variant("NOPE"); ok || p.IsBundle() {
		t.Fatal("unexpected variant or bundle")
	}
}

func TestAssetInput(t *testing.T) {
	in, err := AssetInput{FileID: ids.New(), Name: " Dos ", Role: RoleDesign}.normalize(polo(), true)
	if err != nil || in.Scope != ScopeOrder || in.Name != "Dos" {
		t.Fatalf("asset input: %+v %v", in, err)
	}
	if _, err := (AssetInput{FileID: "x", Role: "x", Scope: "x", Notes: strings.Repeat("n", 2001)}).normalize(polo(), true); err == nil {
		t.Fatal("invalid asset accepted")
	}
	if _, err := (AssetInput{Name: "n", Role: RoleOther}).normalize(polo(), false); err != nil {
		t.Fatalf("update without file rejected: %v", err)
	}
	_, err = AssetInput{FileID: ids.New(), Name: "n", Role: RoleOther, Values: map[string]string{"size": "XS", "colour": "navy"}}.normalize(polo(), true)
	if f := problem.From(err).Fields; f["values"] != "not_found" || f["values.colour"] != "not_an_axis" {
		t.Fatalf("asset variants: %v", f)
	}
}
