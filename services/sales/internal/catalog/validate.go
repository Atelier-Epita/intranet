package catalog

import (
	"fmt"
	"net/url"
	"slices"
	"sort"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/sales/internal/pricing"
)

// validateFields checks the fields that need neither the category nor other products.
func validateFields(p Product, f map[string]string) {
	if !skuRe.MatchString(p.SKU) {
		f["sku"] = "format"
	}
	if p.Name == "" || len([]rune(p.Name)) > MaxName {
		f["name"] = "required"
	}
	if len([]rune(p.Description)) > MaxDescription {
		f["description"] = "max"
	}
	if !slices.Contains(Kinds, p.Kind) {
		f["kind"] = "oneof"
	}
	if len([]rune(p.Unit)) > MaxUnit {
		f["unit"] = "max"
	}
	if !slices.Contains(pricing.Rates, p.VATRateBP) {
		f["vat_rate_bp"] = "oneof"
	}
	if p.CostCents != nil && (*p.CostCents < 0 || *p.CostCents > MaxPriceCents) {
		f["cost_cents"] = "range"
	}
	if !slices.Contains(pricing.Rates, p.CostVATRateBP) {
		f["cost_vat_rate_bp"] = "oneof"
	}
	if p.SupplierURL != "" && !webURL(p.SupplierURL) {
		f["supplier_url"] = "url"
	}
	for field, id := range map[string]string{"category_id": p.CategoryID, "supplier_id": p.SupplierID, "inventory_item_id": p.InventoryItemID} {
		if id != "" && !ids.Valid(id) {
			f[field] = "format"
		}
	}
	if p.SupplierID == "" && p.SupplierRef != "" {
		f["supplier_ref"] = "requires_supplier"
	}
	if len([]rune(p.SupplierRef)) > MaxRef {
		f["supplier_ref"] = "max"
	}
	validateTasks(p.Tasks, "", f)
	validateFieldDefs(p.Fields, f)
	validatePosition(p.Position, f)
	validateComponentsShape(p, f)
}

// webURL reports whether s is an http(s) address: it is shown as a link, so no other scheme passes.
func webURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && len(s) <= MaxURL && (u.Scheme == "https" || u.Scheme == "http") && u.Host != ""
}

// validateTasks adds the errors of ts to f under prefix+"tasks[i].<field>".
func validateTasks(ts []TaskTemplate, prefix string, f map[string]string) {
	if len(ts) > MaxTasks {
		f[prefix+"tasks"] = "max"
		return
	}
	seen := map[string]bool{}
	for i, t := range ts {
		at := fmt.Sprintf("%stasks[%d].", prefix, i)
		switch key := strings.ToLower(t.Name); {
		case t.Name == "" || len([]rune(t.Name)) > MaxName:
			f[at+"name"] = "required"
		case seen[key]:
			f[at+"name"] = "duplicate"
		default:
			seen[key] = true
		}
		if t.Mode != TaskPerOrder && t.Mode != TaskPerUnit {
			f[at+"mode"] = "oneof"
		}
		if len([]rune(t.Description)) > MaxDescription {
			f[at+"description"] = "max"
		}
	}
}

func validateComponentsShape(p Product, f map[string]string) {
	if len(p.Components) > MaxComponents {
		f["components"] = "max"
		return
	}
	if p.IsBundle() && len(p.Variants) > 0 {
		f["components"] = "bundle_with_variants"
	}
	seen := map[string]bool{}
	for i, c := range p.Components {
		at := fmt.Sprintf("components[%d].", i)
		key := c.ProductID + "/" + c.VariantSKU
		switch {
		case !ids.Valid(c.ProductID):
			f[at+"product_id"] = "format"
		case c.ProductID == p.ID:
			f[at+"product_id"] = "self"
		case seen[key]:
			f[at+"product_id"] = "duplicate"
		}
		seen[key] = true
		if c.Quantity < 1 || c.Quantity > MaxComponentQty {
			f[at+"quantity"] = "range"
		}
	}
}

// validateWithSchema checks the default attribute values and the variants against schema, with the
// choices p has of its own.
func validateWithSchema(p Product, schema Schema, f map[string]string) {
	for k, opts := range p.AttributeOptions {
		if len(opts) > MaxOptions || slices.ContainsFunc(opts, func(o string) bool { return len([]rune(o)) > MaxLabel }) {
			f["attribute_options."+k] = "max"
		}
	}
	schema = schema.With(p.AttributeOptions)
	schema.ValidateValues(p.Attributes, false, "attributes.", f)
	if len(p.VariantAxes) > MaxVariantAxes {
		f["variant_axes"] = "max"
		return
	}
	for i, a := range p.VariantAxes {
		_, ok := schema.Get(a)
		if !ok || slices.Index(p.VariantAxes, a) != i {
			f[fmt.Sprintf("variant_axes[%d]", i)] = "invalid"
		}
		if _, fixed := p.Attributes[a]; fixed {
			f["attributes."+a] = "variant_axis"
		}
	}
	if len(p.VariantAxes) == 0 && len(p.Variants) > 0 {
		f["variants"] = "requires_axes"
	}
	validateVariants(p, schema, f)
}

func validateVariants(p Product, schema Schema, f map[string]string) {
	if len(p.Variants) > MaxVariants {
		f["variants"] = "max"
		return
	}
	skus := map[string]bool{p.SKU: true}
	combos := map[string]bool{}
	for i, v := range p.Variants {
		at := fmt.Sprintf("variants[%d].", i)
		switch {
		case !skuRe.MatchString(v.SKU):
			f[at+"sku"] = "format"
		case skus[v.SKU]:
			f[at+"sku"] = "duplicate"
		}
		skus[v.SKU] = true
		if v.InventoryItemID != "" && !ids.Valid(v.InventoryItemID) {
			f[at+"inventory_item_id"] = "format"
		}
		for k := range v.Values {
			if !slices.Contains(p.VariantAxes, k) {
				f[at+"values."+k] = "not_an_axis"
			}
		}
		for _, a := range p.VariantAxes {
			if _, ok := v.Values[a]; !ok {
				f[at+"values."+a] = "required"
			}
		}
		schema.ValidateValues(v.Values, false, at+"values.", f)
		if key := comboKey(p.VariantAxes, v.Values); combos[key] {
			f[at+"values"] = "duplicate"
		} else {
			combos[key] = true
		}
	}
}

func comboKey(axes []string, values map[string]string) string {
	parts := make([]string, 0, len(axes))
	for _, a := range axes {
		parts = append(parts, a+"="+values[a])
	}
	sort.Strings(parts)
	return strings.Join(parts, "\x00")
}
