package api

import (
	"cmp"
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/csvimport"
	"github.com/Atelier-Epita/intranet/pkg/csvx"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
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
	hasCost, hasVAT, hasCostVAT, hasActive bool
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
	{Name: "cost_vat_rate", Get: func(r productRow) string { return formatHundredths(int64(r.CostVATRateBP), true) },
		Set: func(r *productRow, v string) error {
			bp, err := parseHundredths(v)
			r.CostVATRateBP, r.hasCostVAT = int(bp), true
			return err
		}},
	{Name: "category", Get: func(r productRow) string { return r.Category }, Set: set(func(r *productRow, v string) { r.Category = v })},
	{Name: "active", Get: func(r productRow) string { return strconv.FormatBool(r.Active) },
		Set: func(r *productRow, v string) (err error) {
			r.Active, err = parseBool(v)
			r.hasActive = true
			return err
		}},
	{Name: "description", Get: func(r productRow) string { return r.Description }, Set: set(func(r *productRow, v string) { r.Description = v })},
	{Name: "supplier_id", Get: func(r productRow) string { return r.SupplierID }, Set: set(func(r *productRow, v string) { r.SupplierID = v })},
	{Name: "supplier_ref", Get: func(r productRow) string { return r.SupplierRef }, Set: set(func(r *productRow, v string) { r.SupplierRef = v })},
	{Name: "supplier_url", Get: func(r productRow) string { return r.SupplierURL }, Set: set(func(r *productRow, v string) { r.SupplierURL = v })},
	{Name: "inventory_item_id", Get: func(r productRow) string { return r.InventoryItemID },
		Set: set(func(r *productRow, v string) { r.InventoryItemID = v })},
	{Name: "attributes", Get: func(r productRow) string { return csvx.FormatPairs(r.Attributes) },
		Set: func(r *productRow, v string) (err error) { r.Attributes, err = csvx.ParsePairs(v); return err }},
}

// withDefaults fills the empty cells of r from cur (an update keeps the current values), or with
// the creation defaults (an active good at 20 % VAT) when cur is nil.
func (r productRow) withDefaults(cur *catalog.ProductInput) catalog.ProductInput {
	in, def := r.ProductInput, catalog.ProductInput{Kind: catalog.KindGood, VATRateBP: 2000, Active: true}
	if cur != nil {
		def = *cur
		for _, f := range []struct{ dst, src *string }{
			{&in.Unit, &def.Unit}, {&in.Description, &def.Description}, {&in.SupplierID, &def.SupplierID},
			{&in.SupplierRef, &def.SupplierRef}, {&in.SupplierURL, &def.SupplierURL}, {&in.InventoryItemID, &def.InventoryItemID}, {&in.CategoryID, &def.CategoryID},
		} {
			*f.dst = cmp.Or(*f.dst, *f.src)
		}
		if len(in.Attributes) == 0 {
			in.Attributes = def.Attributes
		}
	}
	in.Kind = cmp.Or(in.Kind, def.Kind)
	if !r.hasVAT {
		in.VATRateBP = def.VATRateBP
	}
	if !r.hasCostVAT {
		in.CostVATRateBP = def.CostVATRateBP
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
	catalog    *catalog.Service
	categories map[string]string
	skus       map[string]bool
}

// resolve returns the product updated by r (zero for a creation) and the full input to write.
func (p *productPlan) resolve(ctx context.Context, r productRow) (cur catalog.Product, in catalog.ProductInput, err error) {
	sku := strings.ToUpper(r.SKU)
	if p.skus[sku] {
		return cur, in, problem.Validation(map[string]string{"sku": "duplicate_in_file"})
	}
	p.skus[sku] = true
	if r.Category != "" {
		id, ok := p.categories[r.Category]
		if !ok {
			c, err := p.catalog.FindCategoryByName(ctx, r.Category)
			if err != nil && problem.From(err).Status != http.StatusNotFound {
				return cur, in, err
			}
			id = c.ID
			p.categories[r.Category] = id
		}
		if id == "" {
			return cur, in, problem.Validation(map[string]string{"category": "not_found"})
		}
		r.CategoryID = id
	}
	cur, err = p.catalog.FindProductBySKU(ctx, sku)
	switch {
	case problem.From(err).Status == http.StatusNotFound:
		in = r.withDefaults(nil)
		return cur, in, p.catalog.CheckInput(ctx, "", in)
	case err != nil:
		return cur, in, err
	case cur.SKU != sku:
		return cur, in, problem.Validation(map[string]string{"sku": "variant_sku"})
	}
	keep := cur.Input()
	in = r.withDefaults(&keep)
	in.VariantAxes, in.Variants, in.Components, in.Tasks = keep.VariantAxes, keep.Variants, keep.Components, keep.Tasks
	in.OptionGroups, in.Fields = keep.OptionGroups, keep.Fields
	in.Pricing, in.AttributeOptions = keep.Pricing, keep.AttributeOptions
	return cur, in, p.catalog.CheckInput(ctx, cur.ID, in)
}

// importProducts creates or updates (matched by SKU) the products of a CSV file.
func (h *Handler) importProducts(c *gin.Context) {
	if !h.allow(c, PermProductCreate, catalog.TypeProduct) || !h.allow(c, PermProductUpdate, catalog.TypeProduct) {
		return
	}
	rows, errs, ok := csvimport.Read(c, productColumns)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	plan := &productPlan{catalog: h.Catalog, categories: map[string]string{}, skus: map[string]bool{}}
	targets := make([]catalog.Product, len(rows))
	inputs := make([]catalog.ProductInput, len(rows))
	for i, r := range rows {
		var err error
		if targets[i], inputs[i], err = plan.resolve(ctx, r.Value); err != nil {
			errs = append(errs, csvimport.LineErrors(r.Line, err)...)
		}
	}
	csvimport.Finish(c, len(rows), errs, func() []csvimport.Line {
		out := make([]csvimport.Line, len(rows))
		for i, r := range rows {
			l := csvimport.Line{Line: r.Line, Status: "created"}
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
			out[i] = l
		}
		return out
	})
}

// exportProducts streams the live products (re-importable as is).
func (h *Handler) exportProducts(c *gin.Context) {
	if !h.allow(c, PermProductRead, catalog.TypeProduct) {
		return
	}
	ctx, st := c.Request.Context(), h.Catalog.Store
	rec := st.Record(ctx, "sales.product.export", catalog.Collection(catalog.TypeProduct).String())
	if err := st.Tx(ctx, []audit.Record{rec}, func(context.Context) error { return nil }); err != nil {
		httpx.Fail(c, problem.Unavailable("audit unavailable").Wrap(err))
		return
	}
	names := map[string]string{}
	out, err := csvimport.Export(c, "produits.csv", productColumns)
	var after *pagination.Cursor
	for err == nil {
		var ps []catalog.Product
		if ps, err = h.Catalog.ListProducts(ctx, catalog.ProductFilter{}, after, 500); err != nil || len(ps) == 0 {
			break
		}
		for _, p := range ps {
			if err = out.Write(h.exportRow(ctx, names, p)); err != nil {
				break
			}
		}
		after = &pagination.Cursor{ID: ps[len(ps)-1].ID}
	}
	if err == nil {
		err = out.Close()
	}
	if err != nil {
		_ = c.Error(err)
	}
}

func (h *Handler) exportRow(ctx context.Context, names map[string]string, p catalog.Product) productRow {
	if _, ok := names[p.CategoryID]; !ok && p.CategoryID != "" {
		// A category that cannot be read leaves the cell empty.
		cat, _ := h.Catalog.LoadCategory(ctx, p.CategoryID)
		names[p.CategoryID] = cat.Name
	}
	return productRow{ProductInput: p.Input(), ID: p.ID, Category: names[p.CategoryID]}
}
