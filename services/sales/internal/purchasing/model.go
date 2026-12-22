// Package purchasing links the purchases made for an order (supplier cloth, replacement blanks)
// to its lines and items, and computes the trace and the margin of the order from them.
package purchasing

import (
	"context"
	"time"
)

// Link kinds.
const (
	KindPurchase = "purchase" // a finance purchase: its net amount counts as a cost
	KindNeed     = "need"     // a project need not yet bought: followed, but costs nothing yet
)

// MaxLinksPerOrder bounds the links of an order.
const MaxLinksPerOrder = 200

// Type is the resource type of purchase links (audit).
const Type = "purchase_link"

// Link ties a purchase (or a project need) to an order, optionally to one line or item.
type Link struct {
	ID      string `bson:"_id" json:"id"`
	OrderID string `bson:"order_id" json:"order_id"`
	SiteID  string `bson:"site_id" json:"site_id"`
	LineID  string `bson:"line_id,omitempty" json:"line_id,omitempty"`
	ItemID  string `bson:"item_id,omitempty" json:"item_id,omitempty"`
	Kind    string `bson:"kind" json:"kind"`
	// RefID is the finance purchase or the project need.
	RefID string `bson:"ref_id" json:"ref_id"`
	// Title and Status are the purchase as last read from finance.
	Title  string `bson:"title,omitempty" json:"title,omitempty"`
	Status string `bson:"status,omitempty" json:"status,omitempty"`
	// AmountCents is the net amount of the purchase (excluding VAT) as last read from finance.
	AmountCents int64      `bson:"amount_cents" json:"amount_cents"`
	Note        string     `bson:"note,omitempty" json:"note,omitempty"`
	CreatedBy   string     `bson:"created_by" json:"created_by"`
	CreatedAt   time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time  `bson:"updated_at" json:"updated_at"`
	DeletedAt   *time.Time `bson:"deleted_at,omitempty" json:"-"`
}

// PurchaseInfo is what finance says about a purchase.
type PurchaseInfo struct {
	ID       string
	Title    string
	Status   string
	NetCents int64
}

// Purchases reads finance purchases with the caller's permissions.
type Purchases interface {
	Purchase(ctx context.Context, id string) (PurchaseInfo, error)
}

// Counted reports whether a purchase of this status is a cost: requests that were rejected or
// cancelled never reach the supplier.
func Counted(status string) bool {
	return status != "rejected" && status != "cancelled"
}
