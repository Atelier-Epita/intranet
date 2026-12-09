// Package order implements the sales orders: lines priced from the catalogue (bundles expanded
// into component lines), promotions, the status workflow, revisions of confirmed orders and the
// quotes and invoices generated in finance from them.
package order

import (
	"slices"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/services/sales/internal/pricing"
	"github.com/Atelier-Epita/intranet/services/sales/internal/promotion"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// Type is the resource type of orders (ARN segment, event and audit names).
const Type = "order"

// Statuses.
const (
	StatusDraft        = "draft"
	StatusConfirmed    = "confirmed"
	StatusInProduction = "in_production"
	StatusReady        = "ready"
	StatusDelivered    = "delivered"
	StatusClosed       = "closed"
	StatusCancelled    = "cancelled"
)

// Statuses lists the statuses in workflow order.
var Statuses = []string{StatusDraft, StatusConfirmed, StatusInProduction, StatusReady, StatusDelivered, StatusClosed, StatusCancelled}

// Sourcing of a line.
const (
	SourcingResold           = "resold"
	SourcingCustomerSupplied = "customer_supplied"
	SourcingServiceOnly      = "service_only"
)

// Sourcings lists the line sourcings.
var Sourcings = []string{SourcingResold, SourcingCustomerSupplied, SourcingServiceOnly}

// Limits.
const (
	MaxLines       = 150
	MaxQuantity    = 1_000_000
	MaxPriceCents  = 10_000_000_000
	MaxText        = 2000
	MaxSubject     = 300
	MaxFiles       = 20
	MaxPromotions  = 10
	MaxDescription = 1000
)

// Line is one order line. A bundle line is followed by its component lines (ParentLineID set,
// price 0, PerParent units per bundle). NetCents, DiscountCents and Details are computed.
type Line struct {
	ID                    string            `bson:"id" json:"id"`
	ParentLineID          string            `bson:"parent_line_id,omitempty" json:"parent_line_id,omitempty"`
	PerParent             int64             `bson:"per_parent,omitempty" json:"per_parent,omitempty"`
	ProductID             string            `bson:"product_id,omitempty" json:"product_id,omitempty"`
	CategoryID            string            `bson:"category_id,omitempty" json:"category_id,omitempty"`
	SKU                   string            `bson:"sku,omitempty" json:"sku,omitempty"`
	VariantSKU            string            `bson:"variant_sku,omitempty" json:"variant_sku,omitempty"`
	Description           string            `bson:"description" json:"description"`
	Details               string            `bson:"details,omitempty" json:"details,omitempty"`
	Quantity              int64             `bson:"quantity" json:"quantity"`
	Unit                  string            `bson:"unit,omitempty" json:"unit,omitempty"`
	UnitPriceCents        int64             `bson:"unit_price_cents" json:"unit_price_cents"`
	VATRateBP             int               `bson:"vat_rate_bp" json:"vat_rate_bp"`
	DiscountBP            int               `bson:"discount_bp" json:"discount_bp"`
	Sourcing              string            `bson:"sourcing" json:"sourcing"`
	InventoryItemID       string            `bson:"inventory_item_id,omitempty" json:"inventory_item_id,omitempty"`
	Attributes            map[string]string `bson:"attributes" json:"attributes"`
	FileIDs               []string          `bson:"file_ids" json:"file_ids"`
	ReceivedQuantity      int64             `bson:"received_quantity" json:"received_quantity"`
	ReceiptNotes          string            `bson:"receipt_notes,omitempty" json:"receipt_notes,omitempty"`
	ReceiptFileIDs        []string          `bson:"receipt_file_ids,omitempty" json:"receipt_file_ids,omitempty"`
	NetCents              int64             `bson:"net_cents" json:"net_cents"`
	DiscountCents         int64             `bson:"discount_cents" json:"discount_cents"`
	InvoicedQuantity      int64             `bson:"invoiced_quantity" json:"invoiced_quantity"`
	InvoicedDiscountCents int64             `bson:"invoiced_discount_cents" json:"invoiced_discount_cents"`
}

// Component reports whether l is part of a bundle line.
func (l Line) Component() bool { return l.ParentLineID != "" }

// Document kinds and modes.
const (
	DocQuote      = "quote"
	DocInvoice    = "invoice"
	DocCreditNote = "credit_note"

	ModeFull     = "full"
	ModeDeposit  = "deposit"
	ModeDelivery = "delivery"
	// ModeQuote marks an invoice converted from a quote in finance.
	ModeQuote = "quote"
)

// DocLine is the quantity of an order line billed by an invoice, with its share of discounts.
type DocLine struct {
	LineID        string `bson:"line_id" json:"line_id"`
	Quantity      int64  `bson:"quantity" json:"quantity"`
	DiscountCents int64  `bson:"discount_cents" json:"discount_cents"`
}

// RateAmount is an amount excluding VAT for one VAT rate.
type RateAmount struct {
	RateBP int   `bson:"rate_bp" json:"rate_bp"`
	Cents  int64 `bson:"cents" json:"cents"`
}

// Document is a quote, invoice or credit note generated from the order. Key is local; ID is the
// finance document ID, empty while the document is being created. Deposits holds the amounts
// billed by a deposit invoice, or the deposits deducted by a regular invoice.
type Document struct {
	Key        string       `bson:"key" json:"key"`
	ID         string       `bson:"id,omitempty" json:"id,omitempty"`
	Kind       string       `bson:"kind" json:"kind"`
	Mode       string       `bson:"mode,omitempty" json:"mode,omitempty"`
	Number     string       `bson:"number,omitempty" json:"number,omitempty"`
	Status     string       `bson:"status" json:"status"`
	GrossCents int64        `bson:"gross_cents" json:"gross_cents"`
	PaidCents  int64        `bson:"paid_cents" json:"paid_cents"`
	DepositBP  int          `bson:"deposit_bp,omitempty" json:"deposit_bp,omitempty"`
	Lines      []DocLine    `bson:"lines,omitempty" json:"lines,omitempty"`
	Deposits   []RateAmount `bson:"deposits,omitempty" json:"deposits,omitempty"`
	Revision   int          `bson:"revision" json:"revision"`
	Deleted    bool         `bson:"deleted" json:"deleted"`
	CreatedAt  time.Time    `bson:"created_at" json:"created_at"`
}

// DocPending is the status of a document reserved before finance created it.
const DocPending = "pending"

// Order is a customer order, owned by a site.
type Order struct {
	ID           string              `bson:"_id" json:"id"`
	Version      int64               `bson:"version" json:"version"`
	SiteID       string              `bson:"site_id" json:"site_id"`
	Number       string              `bson:"number" json:"number"`
	Status       string              `bson:"status" json:"status"`
	CustomerID   string              `bson:"customer_id,omitempty" json:"customer_id,omitempty"`
	Subject      string              `bson:"subject" json:"subject"`
	Notes        string              `bson:"notes" json:"notes"`
	DeliveryDate string              `bson:"delivery_date,omitempty" json:"delivery_date,omitempty"`
	Lines        []Line              `bson:"lines" json:"lines"`
	Promotions   []promotion.Applied `bson:"promotions" json:"promotions"`
	Totals       pricing.Totals      `bson:"totals" json:"totals"`
	Revision     int                 `bson:"revision" json:"revision"`
	// ProjectID is the project created from the order, whose production items are tracked here.
	ProjectID   string     `bson:"project_id,omitempty" json:"project_id,omitempty"`
	Documents   []Document `bson:"documents" json:"documents"`
	SearchTerms []string   `bson:"search_terms" json:"-"`
	CreatedBy   string     `bson:"created_by" json:"created_by"`
	CreatedAt   time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time  `bson:"updated_at" json:"updated_at"`
	ConfirmedAt *time.Time `bson:"confirmed_at,omitempty" json:"confirmed_at,omitempty"`
	DeletedAt   *time.Time `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}

// ARN returns the identifier of an order.
func ARN(site, id string) arn.ARN { return arn.New(store.Service, site, Type, id) }

// Collection is the pattern covering the orders of a site ("*" for all sites).
func Collection(site string) arn.ARN { return arn.New(store.Service, site, Type, arn.Wildcard) }

// SiteARN returns the identifier of a site, the authz parent of its orders.
func SiteARN(site string) arn.ARN { return arn.New("settings", site, "site", site) }

// ARN returns the identifier of o.
func (o Order) ARN() arn.ARN { return ARN(o.SiteID, o.ID) }

// Parents returns the authz parents of o.
func (o Order) Parents() []arn.ARN { return []arn.ARN{SiteARN(o.SiteID)} }

// Line returns the line with id.
func (o Order) Line(id string) (Line, bool) {
	i := slices.IndexFunc(o.Lines, func(l Line) bool { return l.ID == id })
	if i < 0 {
		return Line{}, false
	}
	return o.Lines[i], true
}

// Editable reports whether the lines of o can still change (amendments after confirmation).
func (o Order) Editable() bool {
	return o.Status != StatusClosed && o.Status != StatusCancelled && o.DeletedAt == nil
}

// Live returns the documents not deleted in finance.
func (o Order) Live() []Document {
	return slices.DeleteFunc(slices.Clone(o.Documents), func(d Document) bool { return d.Deleted })
}

// HasInvoices reports whether a live invoice was generated from o.
func (o Order) HasInvoices() bool {
	return slices.ContainsFunc(o.Live(), func(d Document) bool { return d.Kind == DocInvoice })
}
