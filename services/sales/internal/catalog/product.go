package catalog

import (
	"regexp"
	"strings"
	"time"
)

// Product kinds.
const (
	KindGood    = "good"
	KindService = "service"
	KindDesign  = "design"
)

// Kinds lists the product kinds.
var Kinds = []string{KindGood, KindService, KindDesign}

// Task template modes.
const (
	TaskPerOrder = "per_order"
	TaskPerUnit  = "per_unit"
)

// Product limits.
const (
	MaxSKU          = 40
	MaxUnit         = 16
	MaxRef          = 100
	MaxPriceCents   = 10_000_000_000
	MaxVariantAxes  = 3
	MaxVariants     = 400
	MaxURL          = 2000
	MaxComponents   = 20
	MaxComponentQty = 1000
	MaxTasks        = 20
)

var skuRe = regexp.MustCompile(`^[A-Z0-9][A-Z0-9._-]{0,39}$`)

// Variant is a sellable combination of the variant axes values (e.g. size M, colour navy). A
// combination without a variant does not exist.
type Variant struct {
	SKU    string            `bson:"sku" json:"sku"`
	Values map[string]string `bson:"values" json:"values"`
	// CostCents is the supplier price excluding VAT; nil is the one of the article.
	CostCents *int64 `bson:"cost_cents,omitempty" json:"cost_cents,omitempty"`
	// Pricing replaces the rule of the article, unless it is PriceInherit.
	Pricing         PriceRule `bson:"pricing" json:"pricing"`
	InventoryItemID string    `bson:"inventory_item_id,omitempty" json:"inventory_item_id,omitempty"`
	Active          bool      `bson:"active" json:"active"`
	// PriceCents and FullCostCents are computed (see reprice).
	PriceCents    int64  `bson:"price_cents" json:"price_cents"`
	FullCostCents *int64 `bson:"-" json:"full_cost_cents,omitempty"`
}

// Component is one product of a bundle, expanded into its own order line at order creation.
type Component struct {
	ProductID  string `bson:"product_id" json:"product_id"`
	VariantSKU string `bson:"variant_sku,omitempty" json:"variant_sku,omitempty"`
	Quantity   int    `bson:"quantity" json:"quantity"`
}

// TaskTemplate generates the production tasks of the product: once per order or once per unit.
type TaskTemplate struct {
	Name        string `bson:"name" json:"name"`
	Mode        string `bson:"mode" json:"mode"`
	Description string `bson:"description,omitempty" json:"description,omitempty"`
}

// Product is a sellable catalogue entry. Amounts are in cents, VAT rates in basis points.
type Product struct {
	ID          string `bson:"_id" json:"id"`
	Version     int64  `bson:"version" json:"version"`
	SKU         string `bson:"sku" json:"sku"`
	Name        string `bson:"name" json:"name"`
	Description string `bson:"description" json:"description"`
	Kind        string `bson:"kind" json:"kind"`
	Unit        string `bson:"unit" json:"unit"`
	// PriceCents is typed when Pricing is fixed, else computed.
	PriceCents int64     `bson:"price_cents" json:"price_cents"`
	Pricing    PriceRule `bson:"pricing" json:"pricing"`
	VATRateBP  int       `bson:"vat_rate_bp" json:"vat_rate_bp"`
	// CostCents is the supplier price excluding VAT. CostVATRateBP is the VAT paid on it that cannot
	// be recovered, 0 when there is none; FullCostCents includes it.
	CostCents       *int64            `bson:"cost_cents,omitempty" json:"cost_cents,omitempty"`
	CostVATRateBP   int               `bson:"cost_vat_rate_bp" json:"cost_vat_rate_bp"`
	FullCostCents   *int64            `bson:"-" json:"full_cost_cents,omitempty"`
	Active          bool              `bson:"active" json:"active"`
	CategoryID      string            `bson:"category_id,omitempty" json:"category_id,omitempty"`
	SupplierID      string            `bson:"supplier_id,omitempty" json:"supplier_id,omitempty"`
	SupplierRef     string            `bson:"supplier_ref,omitempty" json:"supplier_ref,omitempty"`
	SupplierURL     string            `bson:"supplier_url,omitempty" json:"supplier_url,omitempty"`
	InventoryItemID string            `bson:"inventory_item_id,omitempty" json:"inventory_item_id,omitempty"`
	Attributes      map[string]string `bson:"attributes" json:"attributes"`
	// AttributeOptions replaces the choices of enum attributes for this product.
	AttributeOptions map[string][]string `bson:"attribute_options,omitempty" json:"attribute_options,omitempty"`
	VariantAxes      []string            `bson:"variant_axes" json:"variant_axes"`
	Variants         []Variant           `bson:"variants" json:"variants"`
	Components       []Component         `bson:"components" json:"components"`
	Tasks            []TaskTemplate      `bson:"tasks" json:"tasks"`
	Position         int                 `bson:"position" json:"position"`
	OptionGroups     List[OptionGroup]   `bson:"option_groups" json:"option_groups"`
	Fields           List[Field]         `bson:"fields" json:"fields"`
	SKUKeys          []string            `bson:"sku_keys,omitempty" json:"-"`
	SearchTerms      []string            `bson:"search_terms" json:"-"`
	CreatedBy        string              `bson:"created_by" json:"created_by"`
	CreatedAt        time.Time           `bson:"created_at" json:"created_at"`
	UpdatedAt        time.Time           `bson:"updated_at" json:"updated_at"`
	DeletedAt        *time.Time          `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
	PurgeAt          *time.Time          `bson:"purge_at,omitempty" json:"-"`
}

// IsBundle reports whether p is composed of other products.
func (p Product) IsBundle() bool { return len(p.Components) > 0 }

// Variant returns the variant with sku.
func (p Product) Variant(sku string) (Variant, bool) {
	for _, v := range p.Variants {
		if v.SKU == sku {
			return v, true
		}
	}
	return Variant{}, false
}

// ProductInput holds the editable fields of a product.
type ProductInput struct {
	SKU              string              `json:"sku" binding:"max=40"`
	Name             string              `json:"name" binding:"max=200"`
	Description      string              `json:"description" binding:"max=5000"`
	Kind             string              `json:"kind" binding:"max=16"`
	Unit             string              `json:"unit" binding:"max=16"`
	PriceCents       int64               `json:"price_cents"`
	Pricing          PriceRule           `json:"pricing"`
	VATRateBP        int                 `json:"vat_rate_bp"`
	CostCents        *int64              `json:"cost_cents"`
	CostVATRateBP    int                 `json:"cost_vat_rate_bp"`
	Active           bool                `json:"active"`
	CategoryID       string              `json:"category_id" binding:"max=26"`
	SupplierID       string              `json:"supplier_id" binding:"max=26"`
	SupplierRef      string              `json:"supplier_ref" binding:"max=100"`
	SupplierURL      string              `json:"supplier_url" binding:"max=2000"`
	InventoryItemID  string              `json:"inventory_item_id" binding:"max=26"`
	Attributes       map[string]string   `json:"attributes" binding:"max=180"`
	AttributeOptions map[string][]string `json:"attribute_options" binding:"max=180"`
	VariantAxes      []string            `json:"variant_axes" binding:"max=3"`
	Variants         []Variant           `json:"variants" binding:"max=400"`
	Components       []Component         `json:"components" binding:"max=20"`
	Tasks            []TaskTemplate      `json:"tasks" binding:"max=20"`
	// Position is kept when nil; a new product, or one changing category, then goes last.
	Position     *int          `json:"position"`
	OptionGroups []OptionGroup `json:"option_groups" binding:"max=30"`
	Fields       []Field       `json:"fields" binding:"max=30"`
}

// Input returns the editable fields of p (used to apply partial changes such as bulk edits),
// without its position, which is then kept.
func (p Product) Input() ProductInput {
	return ProductInput{
		SKU: p.SKU, Name: p.Name, Description: p.Description, Kind: p.Kind, Unit: p.Unit, PriceCents: p.PriceCents,
		VATRateBP: p.VATRateBP, CostCents: p.CostCents, Active: p.Active, CategoryID: p.CategoryID,
		SupplierID: p.SupplierID, SupplierRef: p.SupplierRef, InventoryItemID: p.InventoryItemID,
		Attributes: p.Attributes, VariantAxes: p.VariantAxes, Variants: p.Variants, Components: p.Components, Tasks: p.Tasks,
		OptionGroups: p.OptionGroups, Fields: p.Fields, Pricing: p.Pricing, CostVATRateBP: p.CostVATRateBP,
		SupplierURL: p.SupplierURL, AttributeOptions: p.AttributeOptions,
	}
}

func normalizeProduct(in ProductInput) ProductInput {
	trim := strings.TrimSpace
	in.SKU = strings.ToUpper(trim(in.SKU))
	in.Name, in.Description, in.Unit = trim(in.Name), trim(in.Description), trim(in.Unit)
	in.Kind, in.CategoryID, in.SupplierID = trim(in.Kind), trim(in.CategoryID), trim(in.SupplierID)
	in.SupplierRef, in.SupplierURL, in.InventoryItemID = trim(in.SupplierRef), trim(in.SupplierURL), trim(in.InventoryItemID)
	in.Pricing.Mode = trim(in.Pricing.Mode)
	in.AttributeOptions = normalizeOptions(in.AttributeOptions)
	in.Attributes = cleanValues(in.Attributes)
	axes := []string{}
	for _, a := range in.VariantAxes {
		axes = append(axes, trim(a))
	}
	in.VariantAxes = axes
	vs := make([]Variant, 0, len(in.Variants))
	for _, v := range in.Variants {
		v.SKU, v.InventoryItemID, v.Values = strings.ToUpper(trim(v.SKU)), trim(v.InventoryItemID), cleanValues(v.Values)
		v.Pricing.Mode = trim(v.Pricing.Mode)
		vs = append(vs, v)
	}
	in.Variants = vs
	cs := make([]Component, 0, len(in.Components))
	for _, c := range in.Components {
		c.ProductID, c.VariantSKU = trim(c.ProductID), strings.ToUpper(trim(c.VariantSKU))
		cs = append(cs, c)
	}
	in.Components = cs
	in.Tasks = normalizeTasks(in.Tasks)
	in.OptionGroups, in.Fields = normalizeGroups(in.OptionGroups), normalizeFields(in.Fields)
	return in
}

func normalizeTasks(in []TaskTemplate) []TaskTemplate {
	ts := make([]TaskTemplate, 0, len(in))
	for _, t := range in {
		t.Name, t.Mode, t.Description = strings.TrimSpace(t.Name), strings.TrimSpace(t.Mode), strings.TrimSpace(t.Description)
		ts = append(ts, t)
	}
	return ts
}

func (p *Product) apply(in ProductInput) {
	p.SKU, p.Name, p.Description, p.Kind, p.Unit = in.SKU, in.Name, in.Description, in.Kind, in.Unit
	p.PriceCents, p.VATRateBP, p.CostCents, p.Active = in.PriceCents, in.VATRateBP, in.CostCents, in.Active
	p.CategoryID, p.SupplierID, p.SupplierRef, p.InventoryItemID = in.CategoryID, in.SupplierID, in.SupplierRef, in.InventoryItemID
	p.Attributes, p.VariantAxes, p.Variants, p.Components, p.Tasks = in.Attributes, in.VariantAxes, in.Variants, in.Components, in.Tasks
	p.OptionGroups, p.Fields = in.OptionGroups, in.Fields
	p.Pricing, p.CostVATRateBP, p.SupplierURL, p.AttributeOptions = in.Pricing, in.CostVATRateBP, in.SupplierURL, in.AttributeOptions
	if in.Position != nil {
		p.Position = *in.Position
	}
}

// skuKeys returns the unique keys of a live product: its SKU and its variant SKUs.
func (p Product) skuKeys() []string {
	out := []string{p.SKU}
	for _, v := range p.Variants {
		out = append(out, v.SKU)
	}
	return out
}
