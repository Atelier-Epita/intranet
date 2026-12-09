package api

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/csvx"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// productRow is one CSV line: the scalar product fields, the category by name and the default
// attribute values. Variants, bundle components and task templates are edited in the UI and kept
// as they are when a product is updated by an import; so are the fields of empty cells.
type productRow struct {
	catalog.ProductInput
	ID       string
	Category string
	// has* tell which optional cells were filled: empty ones default on creation and keep the
	// current value on update.
	hasCost, hasVAT, hasActive bool
}

func set(fn func(*productRow, string)) func(*productRow, string) error {
	return func(r *productRow, v string) error { fn(r, v); return nil }
}

var productColumns = []csvx.Column[productRow]{
	{Name: "id", Get: func(r productRow) string { return r.ID }},
	{Name: "sku", Required: true, Get: func(r productRow) string { return r.SKU }, Set: set(func(r *productRow, v string) { r.SKU = v })},
	{Name: "name", Required: true, Get: func(r productRow) string { return r.Name }, Set: set(func(r *productRow, v string) { r.Name = v })},
	{Name: "kind", Get: func(r productRow) string { return r.Kind }, Set: set(func(r *productRow, v string) { r.Kind = v })},
	{Name: "unit", Get: func(r productRow) string { return r.Unit }, Set: set(func(r *productRow, v string) { r.Unit = v })},
	{Name: "price", Required: true, Get: func(r productRow) string { return formatHundredths(r.PriceCents, false) },
		Set: func(r *productRow, v string) (err error) { r.PriceCents, err = parseHundredths(v); return err }},
	{Name: "vat_rate", Get: func(r productRow) string { return formatHundredths(int64(r.VATRateBP), true) },
		Set: func(r *productRow, v string) error {
			bp, err := parseHundredths(v)
			r.VATRateBP, r.hasVAT = int(bp), true
			return err
		}},
	{Name: "cost_price", Get: func(r productRow) string {
		if r.CostCents == nil {
			return ""
		}
		return formatHundredths(*r.CostCents, false)
	}, Set: func(r *productRow, v string) error {
		cost, err := parseHundredths(v)
		r.CostCents, r.hasCost = &cost, true
		return err
	}},
	{Name: "category", Get: func(r productRow) string { return r.Category }, Set: set(func(r *productRow, v string) { r.Category = v })},
	{Name: "active", Get: func(r productRow) string { return map[bool]string{true: "true", false: "false"}[r.Active] },
		Set: func(r *productRow, v string) (err error) {
			r.Active, err = parseBool(v)
			r.hasActive = true
			return err
		}},
	{Name: "description", Get: func(r productRow) string { return r.Description }, Set: set(func(r *productRow, v string) { r.Description = v })},
	{Name: "supplier_id", Get: func(r productRow) string { return r.SupplierID }, Set: set(func(r *productRow, v string) { r.SupplierID = v })},
	{Name: "supplier_ref", Get: func(r productRow) string { return r.SupplierRef }, Set: set(func(r *productRow, v string) { r.SupplierRef = v })},
	{Name: "inventory_item_id", Get: func(r productRow) string { return r.InventoryItemID },
		Set: set(func(r *productRow, v string) { r.InventoryItemID = v })},
	{Name: "attributes", Get: func(r productRow) string { return formatPairs(r.Attributes) },
		Set: func(r *productRow, v string) (err error) { r.Attributes, err = parsePairs(v); return err }},
}

// withDefaults fills the empty cells of r from cur (an update keeps the current values), or with
// the creation defaults (an active good at 20 % VAT) when cur is nil.
func (r productRow) withDefaults(cur *catalog.ProductInput) catalog.ProductInput {
	in, def := r.ProductInput, catalog.ProductInput{Kind: catalog.KindGood, VATRateBP: 2000, Active: true}
	if cur != nil {
		def = *cur
		for _, f := range []struct{ dst, src *string }{
			{&in.Unit, &def.Unit}, {&in.Description, &def.Description}, {&in.SupplierID, &def.SupplierID},
			{&in.SupplierRef, &def.SupplierRef}, {&in.InventoryItemID, &def.InventoryItemID}, {&in.CategoryID, &def.CategoryID},
		} {
			if *f.dst == "" {
				*f.dst = *f.src
			}
		}
		if len(in.Attributes) == 0 {
			in.Attributes = def.Attributes
		}
	}
	if in.Kind == "" {
		in.Kind = def.Kind
	}
	if !r.hasVAT {
		in.VATRateBP = def.VATRateBP
	}
	if !r.hasActive {
		in.Active = def.Active
	}
	if !r.hasCost {
		in.CostCents = def.CostCents
	}
	return in
}

// productPlan resolves the import rows: target product (by SKU) and category (by name).
type productPlan struct {
	h          *Handler
	categories map[string]string
	skus       map[string]int
}

// resolve returns the product updated by r (zero for a creation) and the full input to write.
func (p *productPlan) resolve(ctx context.Context, line int, r productRow) (catalog.Product, catalog.ProductInput, error) {
	sku := strings.ToUpper(strings.TrimSpace(r.SKU))
	if prev, dup := p.skus[sku]; dup && prev != line {
		return catalog.Product{}, r.ProductInput, problem.Validation(map[string]string{"sku": "duplicate_in_file"})
	}
	p.skus[sku] = line
	var categoryID string
	if name := strings.TrimSpace(r.Category); name != "" {
		id, ok := p.categories[name]
		if !ok {
			c, found, err := p.h.Catalog.FindCategoryByName(ctx, name)
			if err != nil {
				return catalog.Product{}, r.ProductInput, err
			}
			if found {
				id = c.ID
			}
			p.categories[name] = id
		}
		if id == "" {
			return catalog.Product{}, r.ProductInput, problem.Validation(map[string]string{"category": "not_found"})
		}
		categoryID = id
	}
	cur, found, err := p.h.Catalog.FindProductBySKU(ctx, sku)
	switch {
	case err != nil:
		return cur, r.ProductInput, err
	case !found:
		r.CategoryID = categoryID
		in := r.withDefaults(nil)
		return catalog.Product{}, in, p.h.Catalog.CheckInput(ctx, "", in)
	case cur.SKU != sku:
		return cur, r.ProductInput, problem.Validation(map[string]string{"sku": "variant_sku"})
	}
	keep := cur.Input()
	r.CategoryID = categoryID
	in := r.withDefaults(&keep)
	in.VariantAxes, in.Variants, in.Components, in.Tasks = keep.VariantAxes, keep.Variants, keep.Components, keep.Tasks
	return cur, in, p.h.Catalog.CheckInput(ctx, cur.ID, in)
}

// importProducts creates or updates (matched by SKU) the products of a CSV file.
func (h *Handler) importProducts(c *gin.Context) {
	if !h.allow(c, PermProductCreate, catalog.TypeProduct) || !h.allow(c, PermProductUpdate, catalog.TypeProduct) {
		return
	}
	rows, errs, ok := readUpload(c, productColumns)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	plan := &productPlan{h: h, categories: map[string]string{}, skus: map[string]int{}}
	targets := make([]catalog.Product, len(rows))
	inputs := make([]catalog.ProductInput, len(rows))
	for i, r := range rows {
		cur, in, err := plan.resolve(ctx, r.Line, r.Value)
		if err != nil {
			errs = append(errs, lineErrors(r.Line, err)...)
		}
		targets[i], inputs[i] = cur, in
	}
	finishImport(c, len(rows), errs, func() []importLine {
		out := make([]importLine, 0, len(rows))
		for i, r := range rows {
			l := importLine{Line: r.Line, Status: "created"}
			var p catalog.Product
			var err error
			if targets[i].ID == "" {
				p, err = h.Catalog.CreateProduct(ctx, inputs[i])
			} else {
				l.Status = "updated"
				p, err = h.Catalog.UpdateProduct(ctx, targets[i], inputs[i])
			}
			if err != nil {
				l.Status, l.Error = "", problem.From(err).Code
			}
			l.ID = p.ID
			out = append(out, l)
		}
		return out
	})
}

// exportProducts streams the live products (re-importable as is).
func (h *Handler) exportProducts(c *gin.Context) {
	if !h.allow(c, PermProductRead, catalog.TypeProduct) {
		return
	}
	ctx := c.Request.Context()
	rec := store.Record(ctx, "sales.product.export", catalog.Collection(catalog.TypeProduct).String())
	if err := h.Catalog.Store.Tx(ctx, func(context.Context) (store.Effects, error) {
		return store.Effects{Audit: []audit.Record{rec}}, nil
	}); err != nil {
		httpx.Fail(c, problem.Unavailable("audit unavailable").Wrap(err))
		return
	}
	names := map[string]string{}
	out, err := startCSV(c, "produits.csv", productColumns)
	after := ""
	for err == nil {
		var ps []catalog.Product
		if ps, err = h.Catalog.ListProducts(ctx, catalog.ProductFilter{}, after, 500); err != nil || len(ps) == 0 {
			break
		}
		for _, p := range ps {
			if err = out.write(h.exportRow(ctx, names, p)); err != nil {
				break
			}
		}
		after = ps[len(ps)-1].ID
	}
	if err == nil {
		err = out.close()
	}
	if err != nil {
		_ = c.Error(err)
	}
}

func (h *Handler) exportRow(ctx context.Context, names map[string]string, p catalog.Product) productRow {
	r := productRow{ProductInput: p.Input(), ID: p.ID}
	if p.CategoryID != "" {
		if _, ok := names[p.CategoryID]; !ok {
			cat, err := h.Catalog.LoadCategory(ctx, p.CategoryID)
			names[p.CategoryID] = cat.Name
			if err != nil {
				names[p.CategoryID] = ""
			}
		}
		r.Category = names[p.CategoryID]
	}
	return r
}
