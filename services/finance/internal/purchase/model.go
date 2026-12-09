// Package purchase implements purchase requests: request → approval (sensitive) → order →
// reception (published to inventory as finance.purchase.received) → supplier invoice (purchases
// journal entry) → payment.
package purchase

import (
	"strconv"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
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
	money.Line `bson:",inline"`
	ID         string `bson:"id" json:"id"`
	ItemID     string `bson:"item_id,omitempty" json:"item_id,omitempty"`
	// ReceivedMilli is the quantity received so far (milli-units).
	ReceivedMilli int64 `bson:"received_milli" json:"received_milli"`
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

// Committed reports whether p counts in budget consumption (approved and beyond).
func (p Purchase) Committed() bool {
	switch p.Status {
	case StatusApproved, StatusOrdered, StatusPartiallyReceived, StatusReceived, StatusInvoiced, StatusPaid:
		return true
	}
	return false
}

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
		ml[i] = l.Line
	}
	f := money.Validate(ml, true)
	in.Title, in.Justification = strings.TrimSpace(in.Title), strings.TrimSpace(in.Justification)
	check := func(ok bool, key, reason string) {
		if !ok {
			f[key] = reason
		}
	}
	check(access.ValidSite(in.SiteID), "site_id", "invalid")
	for _, kv := range [][2]string{{"project_id", in.ProjectID}, {"budget_id", in.BudgetID}, {"supplier_id", in.SupplierID}} {
		check(kv[1] == "" || ids.Valid(kv[1]), kv[0], "invalid")
	}
	check(in.Title != "" && len([]rune(in.Title)) <= 200, "title", "required")
	check(len([]rune(in.Justification)) <= 2000, "justification", "max")
	check(in.Account == "" || (len(in.Account) >= 3 && len(in.Account) <= 20 && in.Account[0] == '6'), "account", "invalid")
	for i, l := range in.Lines {
		check(l.ItemID == "" || ids.Valid(l.ItemID), "lines["+strconv.Itoa(i)+"].item_id", "invalid")
		check(l.Kind == "", "lines["+strconv.Itoa(i)+"].kind", "oneof")
	}
	if len(f) > 0 {
		return problem.Validation(f)
	}
	totals := money.Compute(ml)
	p.Lines = make([]Line, len(in.Lines))
	for i, l := range in.Lines {
		p.Lines[i] = Line{Line: ml[i], ID: strconv.Itoa(i + 1), ItemID: l.ItemID}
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
