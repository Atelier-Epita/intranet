package order

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/pricing"
)

// builder turns line inputs into priced order lines, loading each product once.
type builder struct {
	cat      *catalog.Service
	files    *fileCheck
	tree     catalog.Tree
	products map[string]*catalog.Product
	prev     map[string]Line
	prevList []Line
	f        map[string]string
	kept     map[string]bool
	out      []Line
	// inputIDs maps the path of an input line ("0", "0.1" for its second option) to its line ID.
	inputIDs map[string]string
	// fileIDs and texts measure the personalisations.
	fileIDs map[string]bool
	texts   int
}

func newBuilder(cat *catalog.Service, files Files, prev []Line, f map[string]string) *builder {
	b := &builder{cat: cat, files: newFileCheck(files, prev), products: map[string]*catalog.Product{}, prev: map[string]Line{}, prevList: prev,
		f: f, kept: map[string]bool{}, inputIDs: map[string]string{}, fileIDs: map[string]bool{}}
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

// place is where an input line sits: at the root, or as an option of parent.
type place struct {
	// key prefixes the field errors, path names the line in the input.
	key, path string
	parent    *Line
	// groups are the options accepted by parent.
	groups []catalog.GroupView
	depth  int
}

// build returns the lines of in, depth first: each line is followed by its components then by its
// options. Existing lines (matched by ID) keep their invoiced amounts.
func (b *builder) build(ctx context.Context, in []LineInput) ([]Line, error) {
	var err error
	if len(in) > 0 {
		if b.tree, err = b.cat.Tree(ctx); err != nil {
			return nil, err
		}
	}
	for i, li := range in {
		n := strconv.Itoa(i)
		if err := b.add(ctx, li, place{key: "lines[" + n + "].", path: n}); err != nil {
			return nil, err
		}
	}
	for id, l := range b.prev {
		if !l.Component() && l.InvoicedQuantity > 0 && !b.kept[id] {
			b.f["lines"] = "invoiced_removed"
		}
	}
	if len(b.out) > MaxLines {
		b.f["lines"] = "count"
	}
	return b.out, nil
}

// previous returns the stored version of the input line, checking that it can stay in at.
func (b *builder) previous(li LineInput, at place) (Line, bool) {
	prev, existed := b.prev[li.ID]
	existed = existed && !prev.Component()
	switch {
	case li.ID == "":
		return Line{}, false
	case !existed:
		b.f[at.key+"id"] = "not_found"
		return Line{}, false
	case b.kept[li.ID]:
		b.f[at.key+"id"] = "duplicate"
	case prev.InvoicedQuantity > 0 && prev.ParentLineID != at.parentID():
		b.f[at.key+"id"] = "invoiced"
	}
	b.kept[li.ID] = true
	return prev, true
}

func (at place) parentID() string {
	if at.parent == nil {
		return ""
	}
	return at.parent.ID
}

// add appends the line of li, its components and its options.
func (b *builder) add(ctx context.Context, li LineInput, at place) error {
	prev, existed := b.previous(li, at)
	l := Line{ID: cmp.Or(li.ID, ids.New()), Description: li.Description, Quantity: li.Quantity, Unit: li.Unit, DiscountBP: li.DiscountBP,
		Sourcing: li.Sourcing, Attributes: map[string]string{}, FileIDs: li.FileIDs}
	b.inputIDs[at.path] = l.ID
	if at.parent != nil {
		l.Kind, l.ParentLineID, l.PerParent = KindOption, at.parent.ID, li.Quantity
		l.Quantity = b.times(at.parent.Quantity, li.Quantity, at.key)
	}
	var p *catalog.Product
	if li.ProductID != "" {
		var err error
		if p, err = b.product(ctx, li.ProductID, at.key+"product_id"); err != nil {
			return err
		}
	}
	var conf catalog.Configuration
	if p != nil {
		conf = b.tree.Configure(*p)
		b.fromProduct(&l, *p, li, prev, at.key)
	}
	b.checkOption(li, prev, p, at)
	if li.UnitPriceCents != nil {
		l.UnitPriceCents = *li.UnitPriceCents
	}
	if li.VATRateBP != nil {
		l.VATRateBP = *li.VATRateBP
	}
	l.Sourcing = cmp.Or(l.Sourcing, SourcingServiceOnly)
	if l.FileIDs == nil {
		l.FileIDs = []string{}
	}
	if err := b.files.readable(ctx, l.FileIDs, at.key+"file_ids", b.f); err != nil {
		return err
	}
	var err error
	if l.Personalization, err = b.personalize(ctx, li.Personalization, prev, conf.Fields, at.key); err != nil {
		return err
	}
	b.keepInvoiced(&l, prev, existed, at.key)
	b.out = append(b.out, l)
	if p != nil && p.IsBundle() {
		if err := b.components(ctx, l, *p, at); err != nil {
			return err
		}
	}
	return b.options(ctx, li, l, conf, at)
}

// times returns parent × per, refusing the quantities out of range.
func (b *builder) times(parent, per int64, key string) int64 {
	if parent <= 0 || per <= 0 || parent > MaxQuantity || per > MaxQuantity {
		return 0 // already refused by the checks of the input
	}
	if parent*per > MaxQuantity {
		b.f[key+"quantity"] = "quantity_range"
	}
	return parent * per
}

// checkOption checks that the product of an option is accepted by its parent. An option already on
// the line stays when the catalogue no longer accepts it.
func (b *builder) checkOption(li LineInput, prev Line, p *catalog.Product, at place) {
	switch {
	case at.parent == nil:
	case li.ProductID == "":
		b.f[at.key+"product_id"] = "required"
	case p == nil:
	case p.IsBundle() && len(li.Options) > 0:
		b.f[at.key+"options"] = "bundle_option"
	case p.IsBundle() && at.depth >= MaxOptionDepth:
		b.f[at.key+"product_id"] = "depth"
	case prev.ParentLineID == at.parent.ID && prev.ProductID == p.ID && b.prev[at.parent.ID].ProductID == at.parent.ProductID:
	case !slices.ContainsFunc(at.groups, func(g catalog.GroupView) bool { return b.tree.Covers(g.CategoryID, p.CategoryID) }):
		b.f[at.key+"product_id"] = "not_accepted"
	}
}

// options adds the options of the line l, made from li, against the configuration of its product.
func (b *builder) options(ctx context.Context, li LineInput, l Line, conf catalog.Configuration, at place) error {
	if len(li.Options) > 0 && at.depth >= MaxOptionDepth {
		b.f[at.key+"options"] = "depth"
		return nil
	}
	added := false
	categories := make([]string, 0, len(li.Options))
	for i, o := range li.Options {
		n := strconv.Itoa(i)
		start := len(b.out)
		err := b.add(ctx, o, place{key: at.key + "options[" + n + "].", path: at.path + "." + n, parent: &l,
			groups: conf.OptionGroups, depth: at.depth + 1})
		if err != nil {
			return err
		}
		categories = append(categories, b.out[start].CategoryID)
		added = added || b.prev[o.ID].ParentLineID != l.ID
	}
	for _, g := range conf.OptionGroups {
		// Lowering a maximum does not block the lines already above it.
		if added && g.Max > 0 && b.tree.Count(g.CategoryID, categories) > g.Max {
			b.f[at.key+"options"] = "max"
		}
	}
	return nil
}

// fromProduct fills l from the catalogue product p and its variant.
func (b *builder) fromProduct(l *Line, p catalog.Product, li LineInput, prev Line, key string) {
	if !p.Active && prev.ProductID != p.ID {
		b.f[key+"product_id"] = "inactive"
	}
	l.ProductID, l.CategoryID, l.SKU, l.InventoryItemID = p.ID, p.CategoryID, p.SKU, p.InventoryItemID
	l.UnitPriceCents, l.VATRateBP = p.PriceCents, p.VATRateBP
	l.Description, l.Unit = cmp.Or(l.Description, p.Name), cmp.Or(l.Unit, p.Unit)
	category := b.tree.Effective(p.CategoryID)
	schema := category.Attributes.With(p.AttributeOptions)
	l.Sourcing = cmp.Or(l.Sourcing, category.Defaults.Sourcing, defaultSourcing(p.Kind))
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
		l.UnitPriceCents = v.PriceCents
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
	schema.ValidateValues(values, true, key+"attributes.", b.f)
	l.Attributes, l.Details = values, details(schema, values)
}

// components adds the component lines of the bundle line l, reusing the IDs of the previous
// components at the same position.
func (b *builder) components(ctx context.Context, l Line, p catalog.Product, at place) error {
	var prev []Line
	for _, pl := range b.prevList {
		if pl.ParentLineID == l.ID && pl.Component() {
			prev = append(prev, pl)
		}
	}
	for j, c := range p.Components {
		cp, err := b.product(ctx, c.ProductID, at.key+"product_id")
		if err != nil {
			return err
		}
		if cp == nil {
			return nil
		}
		cl := Line{ID: ids.New(), Kind: KindComponent, ParentLineID: l.ID, PerParent: int64(c.Quantity), ProductID: cp.ID, CategoryID: cp.CategoryID,
			SKU: cp.SKU, Description: cp.Name, Quantity: b.times(l.Quantity, int64(c.Quantity), at.key), Unit: cp.Unit, VATRateBP: cp.VATRateBP,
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
		b.out = append(b.out, cl)
	}
	return nil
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
