package order

import (
	"context"
	"maps"
	"regexp"
	"strconv"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/pricing"
)

var siteRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

// builder turns line inputs into priced order lines, loading each product once.
type builder struct {
	cat      *catalog.Service
	products map[string]*catalog.Product
	prev     map[string]Line
	prevList []Line
	f        map[string]string
	// inputIDs are the IDs of the lines built from each input line.
	inputIDs []string
}

func newBuilder(cat *catalog.Service, prev []Line, f map[string]string) *builder {
	b := &builder{cat: cat, products: map[string]*catalog.Product{}, prev: map[string]Line{}, prevList: prev, f: f}
	for _, l := range prev {
		b.prev[l.ID] = l
	}
	return b
}

// product returns the live product id, or nil after recording a field error.
func (b *builder) product(ctx context.Context, id, key string) (*catalog.Product, error) {
	if p, ok := b.products[id]; ok {
		if p == nil {
			b.f[key] = "not_found"
		}
		return p, nil
	}
	p, err := b.cat.LoadProduct(ctx, id)
	switch {
	case problem.From(err).Status == 404:
		b.products[id] = nil
		b.f[key] = "not_found"
		return nil, nil
	case err != nil:
		return nil, err
	}
	b.products[id] = &p
	return &p, nil
}

func defaultSourcing(kind string) string {
	if kind == catalog.KindGood {
		return SourcingResold
	}
	return SourcingServiceOnly
}

// build returns the lines of in; existing lines (matched by ID) keep their invoiced amounts.
func (b *builder) build(ctx context.Context, in []LineInput) ([]Line, error) {
	var out []Line
	kept := map[string]bool{}
	for i, li := range in {
		key := "lines[" + strconv.Itoa(i) + "]."
		prev, existed := b.prev[li.ID]
		if li.ID != "" && !existed {
			b.f[key+"id"] = "not_found"
		}
		kept[li.ID] = existed
		b.inputIDs = append(b.inputIDs, "")
		l := Line{ID: li.ID, Description: li.Description, Quantity: li.Quantity, Unit: li.Unit, DiscountBP: li.DiscountBP,
			Sourcing: li.Sourcing, Attributes: map[string]string{}, FileIDs: li.FileIDs}
		if l.ID == "" {
			l.ID = ids.New()
		}
		b.inputIDs[i] = l.ID
		var p *catalog.Product
		if li.ProductID != "" {
			var err error
			if p, err = b.product(ctx, li.ProductID, key+"product_id"); err != nil {
				return nil, err
			}
			if p != nil {
				if err := b.fromProduct(ctx, &l, *p, li, prev, key); err != nil {
					return nil, err
				}
			}
		}
		if li.UnitPriceCents != nil {
			l.UnitPriceCents = *li.UnitPriceCents
		}
		if li.VATRateBP != nil {
			l.VATRateBP = *li.VATRateBP
		}
		if l.Sourcing == "" {
			l.Sourcing = SourcingServiceOnly
		}
		if l.FileIDs == nil {
			l.FileIDs = []string{}
		}
		b.keepInvoiced(&l, prev, existed, key)
		out = append(out, l)
		if p != nil && p.IsBundle() {
			comps, err := b.components(ctx, l, *p, key)
			if err != nil {
				return nil, err
			}
			out = append(out, comps...)
		}
	}
	for id, l := range b.prev {
		if !l.Component() && l.InvoicedQuantity > 0 && !kept[id] {
			b.f["lines"] = "invoiced_removed"
		}
	}
	if len(out) > MaxLines {
		b.f["lines"] = "count"
	}
	return out, nil
}

// fromProduct fills l from the catalogue product p and its variant.
func (b *builder) fromProduct(ctx context.Context, l *Line, p catalog.Product, li LineInput, prev Line, key string) error {
	if !p.Active && prev.ProductID != p.ID {
		b.f[key+"product_id"] = "inactive"
	}
	l.ProductID, l.CategoryID, l.SKU, l.InventoryItemID = p.ID, p.CategoryID, p.SKU, p.InventoryItemID
	l.UnitPriceCents, l.VATRateBP = p.PriceCents, p.VATRateBP
	if l.Description == "" {
		l.Description = p.Name
	}
	if l.Unit == "" {
		l.Unit = p.Unit
	}
	if l.Sourcing == "" {
		l.Sourcing = defaultSourcing(p.Kind)
	}
	values := maps.Clone(p.Attributes)
	if values == nil {
		values = map[string]string{}
	}
	switch v, ok := p.Variant(li.VariantSKU); {
	case len(p.Variants) > 0 && li.VariantSKU == "":
		b.f[key+"variant_sku"] = "required"
	case li.VariantSKU != "" && !ok:
		b.f[key+"variant_sku"] = "not_found"
	case ok:
		if !v.Active && prev.VariantSKU != v.SKU {
			b.f[key+"variant_sku"] = "inactive"
		}
		l.VariantSKU, l.SKU = v.SKU, v.SKU
		l.UnitPriceCents += v.PriceDeltaCents
		if v.InventoryItemID != "" {
			l.InventoryItemID = v.InventoryItemID
		}
		maps.Copy(values, v.Values)
	}
	for k, v := range li.Attributes {
		if _, fixed := values[k]; !fixed {
			if v = strings.TrimSpace(v); v != "" {
				values[k] = v
			}
		}
	}
	var schema catalog.Schema
	if p.CategoryID != "" {
		c, err := b.cat.LoadCategory(ctx, p.CategoryID)
		if err != nil && problem.From(err).Status != 404 {
			return err
		}
		schema = c.Attributes
	}
	schema.ValidateValues(values, true, key+"attributes.", b.f)
	l.Attributes, l.Details = values, details(schema, values)
	return nil
}

// components returns the component lines of the bundle line l, reusing the IDs of the previous
// components at the same position.
func (b *builder) components(ctx context.Context, l Line, p catalog.Product, key string) ([]Line, error) {
	var prev []Line
	for _, pl := range b.prevList {
		if pl.ParentLineID == l.ID {
			prev = append(prev, pl)
		}
	}
	out := make([]Line, 0, len(p.Components))
	for j, c := range p.Components {
		cp, err := b.product(ctx, c.ProductID, key+"product_id")
		if err != nil || cp == nil {
			return nil, err
		}
		cl := Line{ID: ids.New(), ParentLineID: l.ID, PerParent: int64(c.Quantity), ProductID: cp.ID, CategoryID: cp.CategoryID,
			SKU: cp.SKU, Description: cp.Name, Quantity: l.Quantity * int64(c.Quantity), Unit: cp.Unit, VATRateBP: cp.VATRateBP,
			Sourcing: defaultSourcing(cp.Kind), InventoryItemID: cp.InventoryItemID, Attributes: map[string]string{}, FileIDs: []string{}}
		if v, ok := cp.Variant(c.VariantSKU); ok {
			cl.VariantSKU, cl.SKU, cl.Description = v.SKU, v.SKU, cp.Name+" ("+v.SKU+")"
			if v.InventoryItemID != "" {
				cl.InventoryItemID = v.InventoryItemID
			}
		}
		if l.Sourcing == SourcingCustomerSupplied {
			cl.Sourcing = SourcingCustomerSupplied
		}
		if j < len(prev) && prev[j].ProductID == cl.ProductID && prev[j].VariantSKU == cl.VariantSKU {
			cl.ID, cl.ReceivedQuantity = prev[j].ID, prev[j].ReceivedQuantity
			cl.InvoicedQuantity = prev[j].InvoicedQuantity
		}
		out = append(out, cl)
	}
	return out, nil
}

// keepInvoiced carries the invoiced amounts and receipt of the previous version of l.
func (b *builder) keepInvoiced(l *Line, prev Line, existed bool, key string) {
	if l.Sourcing == SourcingCustomerSupplied {
		l.UnitPriceCents, l.DiscountBP = 0, 0
	}
	l.NetCents = pricing.LineNet(l.Quantity, l.UnitPriceCents, l.DiscountBP)
	if !existed {
		return
	}
	l.ReceivedQuantity, l.ReceiptNotes, l.ReceiptFileIDs = prev.ReceivedQuantity, prev.ReceiptNotes, prev.ReceiptFileIDs
	l.InvoicedQuantity, l.InvoicedDiscountCents = prev.InvoicedQuantity, prev.InvoicedDiscountCents
	if prev.InvoicedQuantity > 0 && (prev.ProductID != l.ProductID || prev.VariantSKU != l.VariantSKU) {
		b.f[key+"product_id"] = "invoiced"
	}
	if l.Quantity < prev.InvoicedQuantity {
		b.f[key+"quantity"] = "below_invoiced"
	}
}

// details renders the attribute values in schema order ("Taille : M · Brodé : oui").
func details(schema catalog.Schema, values map[string]string) string {
	var parts []string
	for _, a := range schema {
		v, ok := values[a.Key]
		if !ok {
			continue
		}
		if a.Type == catalog.AttrBool {
			v = map[string]string{"true": "oui", "false": "non"}[v]
		}
		parts = append(parts, a.Label+" : "+v)
	}
	return strings.Join(parts, " · ")
}
