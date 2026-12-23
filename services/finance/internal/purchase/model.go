// Package purchase implements purchase requests: request → approval (sensitive) → order →
// reception (published to inventory as finance.purchase.received) → supplier invoice (purchases
// journal entry) → payment.
package purchase

import (
	"strconv"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/valid"
)

// Statuses.
const (
	StatusRequested = "requested"
	StatusApproved  = "approved"
	StatusRefused   = "rejected"
	StatusOrdered   = "ordered"
	// StatusPartiallyReceived: some lines (or quantities) are still awaited.
	StatusPartiallyReceived = "partially_received"
	StatusReceived          = "received"
	StatusInvoiced          = "invoiced"
	StatusPaid              = "paid"
	StatusCancelled         = "cancelled"
)

// Event types published on finance.purchase.v1.
const (
	EventRequested = "finance.purchase.requested"
	EventUpdated   = "finance.purchase.updated"
	EventApproved  = "finance.purchase.approved"
	EventRefused   = "finance.purchase.refused"
	EventOrdered   = "finance.purchase.ordered"
	EventReceived  = "finance.purchase.received"
	EventInvoiced  = "finance.purchase.invoiced"
	EventPaid      = "finance.purchase.paid"
	EventCancelled = "finance.purchase.cancelled"
)

// Line is a purchase line, optionally linked to an inventory item (consumable stock).
type Line struct {
	Kind           string `bson:"kind,omitempty" json:"kind,omitempty"`
	Description    string `bson:"description" json:"description"`
	Quantity       int64  `bson:"quantity" json:"quantity"`
	Unit           string `bson:"unit,omitempty" json:"unit,omitempty"`
	UnitPriceCents int64  `bson:"unit_price_cents" json:"unit_price_cents"`
	VATRateBP      int    `bson:"vat_rate_bp" json:"vat_rate_bp"`
	DiscountBP     int    `bson:"discount_bp" json:"discount_bp"`
	NetCents       int64  `bson:"net_cents" json:"net_cents"`
	VATCents       int64  `bson:"vat_cents" json:"vat_cents"`
	ID             string `bson:"id" json:"id"`
	ItemID         string `bson:"item_id,omitempty" json:"item_id,omitempty"`
	// ReceivedMilli is the quantity received so far (milli-units).
	ReceivedMilli int64 `bson:"received_milli" json:"received_milli"`
}

// maxLines bounds the lines of a purchase.
const maxLines = 200

// LineOf returns the purchase line priced as l.
func LineOf(l money.Line) Line {
	return Line{Kind: l.Kind, Description: l.Description, Quantity: l.Quantity, Unit: l.Unit, UnitPriceCents: l.UnitPriceCents,
		VATRateBP: l.VATRateBP, DiscountBP: l.DiscountBP, NetCents: l.NetCents, VATCents: l.VATCents}
}

func (l Line) money() money.Line {
	return money.Line{Kind: l.Kind, Description: l.Description, Quantity: l.Quantity, Unit: l.Unit, UnitPriceCents: l.UnitPriceCents,
		VATRateBP: l.VATRateBP, DiscountBP: l.DiscountBP}
}

// Purchase is a purchase request and its follow-up.
type Purchase struct {
	ID                  string              `bson:"_id" json:"id"`
	Version             int64               `bson:"version" json:"version"`
	SiteID              string              `bson:"site_id" json:"site_id"`
	ProjectID           string              `bson:"project_id,omitempty" json:"project_id,omitempty"`
	BudgetID            string              `bson:"budget_id,omitempty" json:"budget_id,omitempty"`
	SupplierID          string              `bson:"supplier_id,omitempty" json:"supplier_id,omitempty"`
	SupplierCode        string              `bson:"supplier_code,omitempty" json:"supplier_code,omitempty"`
	Title               string              `bson:"title" json:"title"`
	Justification       string              `bson:"justification,omitempty" json:"justification,omitempty"`
	Account             string              `bson:"account,omitempty" json:"account,omitempty"`
	Lines               []Line              `bson:"lines" json:"lines"`
	Totals              money.Totals        `bson:"totals" json:"totals"`
	GrossCents          int64               `bson:"gross_cents" json:"-"`
	Status              string              `bson:"status" json:"status"`
	RequestedBy         string              `bson:"requested_by" json:"requested_by"`
	ApprovedBy          string              `bson:"approved_by,omitempty" json:"approved_by,omitempty"`
	DecisionComment     string              `bson:"decision_comment,omitempty" json:"decision_comment,omitempty"`
	SupplierInvoiceFile string              `bson:"supplier_invoice_file_id,omitempty" json:"supplier_invoice_file_id,omitempty"`
	SupplierInvoiceRef  string              `bson:"supplier_invoice_ref,omitempty" json:"supplier_invoice_ref,omitempty"`
	SupplierInvoiceDate string              `bson:"supplier_invoice_date,omitempty" json:"supplier_invoice_date,omitempty"`
	PaidCents           int64               `bson:"paid_cents" json:"paid_cents"`
	Receipts            []Receipt           `bson:"receipts,omitempty" json:"receipts,omitempty"`
	SearchTerms         []string            `bson:"search_terms" json:"-"`
	CreatedAt           time.Time           `bson:"created_at" json:"created_at"`
	UpdatedAt           time.Time           `bson:"updated_at" json:"updated_at"`
	ApprovedAt          *time.Time          `bson:"approved_at,omitempty" json:"approved_at,omitempty"`
	OrderedAt           *time.Time          `bson:"ordered_at,omitempty" json:"ordered_at,omitempty"`
	ReceivedAt          *time.Time          `bson:"received_at,omitempty" json:"received_at,omitempty"`
	DeletedAt           *time.Time          `bson:"deleted_at" json:"-"`
	Capabilities        access.Capabilities `bson:"-" json:"capabilities,omitempty"`
}

// ARN returns the identifier of p.
func (p Purchase) ARN() arn.ARN { return access.ARN(access.TypePurchase, p.SiteID, p.ID) }

// Parents returns the authz parents of p.
func (p Purchase) Parents() []arn.ARN { return access.Parents(p.SiteID, p.ProjectID) }

// Input holds the editable fields of a request.
type Input struct {
	SiteID        string `json:"site_id"`
	ProjectID     string `json:"project_id"`
	BudgetID      string `json:"budget_id"`
	SupplierID    string `json:"supplier_id"`
	Title         string `json:"title"`
	Justification string `json:"justification"`
	Account       string `json:"account"`
	Lines         []Line `json:"lines"`
}

func (p *Purchase) apply(in Input) error {
	ml := make([]money.Line, len(in.Lines))
	for i, l := range in.Lines {
		ml[i] = l.money()
	}
	f := valid.Fields(money.Validate(ml, true))
	f.Check(len(in.Lines) <= maxLines, "lines", "count")
	in.Title, in.Justification = strings.TrimSpace(in.Title), strings.TrimSpace(in.Justification)
	f.Check(arn.ValidSlug(in.SiteID), "site_id", "invalid")
	f.Check(valid.OptionalID(in.ProjectID), "project_id", "invalid")
	f.Check(valid.OptionalID(in.BudgetID), "budget_id", "invalid")
	f.Check(valid.OptionalID(in.SupplierID), "supplier_id", "invalid")
	f.Check(valid.Required(in.Title, 200), "title", "required")
	f.Check(valid.Max(in.Justification, 2000), "justification", "max")
	f.Check(in.Account == "" || (len(in.Account) >= 3 && len(in.Account) <= 20 && in.Account[0] == '6'), "account", "invalid")
	for i, l := range in.Lines {
		f.Check(valid.OptionalID(l.ItemID), "lines["+strconv.Itoa(i)+"].item_id", "invalid")
		f.Check(l.Kind == "", "lines["+strconv.Itoa(i)+"].kind", "oneof")
	}
	if err := f.Err(); err != nil {
		return err
	}
	totals := money.Compute(ml)
	p.Lines = make([]Line, len(in.Lines))
	for i, l := range in.Lines {
		p.Lines[i] = LineOf(ml[i])
		p.Lines[i].ID, p.Lines[i].ItemID = strconv.Itoa(i+1), l.ItemID
	}
	p.SiteID, p.ProjectID, p.BudgetID, p.SupplierID = in.SiteID, in.ProjectID, in.BudgetID, in.SupplierID
	p.Title, p.Justification, p.Account, p.Totals, p.GrossCents = in.Title, in.Justification, in.Account, totals, totals.GrossCents
	return nil
}

// ReceivedLine is a received line with an inventory item.
type ReceivedLine struct {
	LineID        string  `json:"line_id"`
	ItemID        string  `json:"item_id"`
	Quantity      float64 `json:"quantity"`
	QuantityMilli int64   `json:"quantity_milli"`
	UnitCostCents int64   `json:"unit_cost_cents"`
}

// ReceivedData is the payload of finance.purchase.received (consumed by inventory).
type ReceivedData struct {
	PurchaseID string         `json:"purchase_id"`
	SiteID     string         `json:"site_id"`
	ProjectID  string         `json:"project_id,omitempty"`
	ReceiptSeq int            `json:"receipt_seq"`
	Lines      []ReceivedLine `json:"lines"`
}

// Data is the payload of the other finance.purchase events.
type Data struct {
	PurchaseID  string `json:"purchase_id"`
	SiteID      string `json:"site_id"`
	ProjectID   string `json:"project_id,omitempty"`
	BudgetID    string `json:"budget_id,omitempty"`
	Status      string `json:"status"`
	RequestedBy string `json:"requested_by"`
	GrossCents  int64  `json:"gross_cents"`
	PaidCents   int64  `json:"paid_cents"`
}

func dataOf(p Purchase) Data {
	return Data{PurchaseID: p.ID, SiteID: p.SiteID, ProjectID: p.ProjectID, BudgetID: p.BudgetID, Status: p.Status,
		RequestedBy: p.RequestedBy, GrossCents: p.GrossCents, PaidCents: p.PaidCents}
}
