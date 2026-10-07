// Package expense implements expense claims (notes de frais): requester → treasurer approval
// (journal entry owed to the member) → reimbursement through a payment. Receipts are files of
// the files service owned by the claim (authorization delegated to finance).
package expense

import (
	"slices"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
)

// Statuses (French slugs).
const (
	StatusDraft      = "brouillon"
	StatusSubmitted  = "soumise"
	StatusApproved   = "approuvee"
	StatusRefused    = "refusee"
	StatusReimbursed = "remboursee"
)

// Event types published on finance.expense.v1.
const (
	EventCreated    = "finance.expense.created"
	EventUpdated    = "finance.expense.updated"
	EventDeleted    = "finance.expense.deleted"
	EventSubmitted  = "finance.expense.submitted"
	EventApproved   = "finance.expense.approved"
	EventRefused    = "finance.expense.refused"
	EventReimbursed = "finance.expense.reimbursed"
)

// MaxReceipts bounds the receipts of a claim.
const MaxReceipts = 10

// Expense is an expense claim.
type Expense struct {
	ID              string              `bson:"_id" json:"id"`
	Version         int64               `bson:"version" json:"version"`
	SiteID          string              `bson:"site_id" json:"site_id"`
	ProjectID       string              `bson:"project_id,omitempty" json:"project_id,omitempty"`
	BudgetID        string              `bson:"budget_id,omitempty" json:"budget_id,omitempty"`
	RequesterID     string              `bson:"requester_id" json:"requester_id"`
	Title           string              `bson:"title" json:"title"`
	Date            string              `bson:"date" json:"date"`
	Category        string              `bson:"category" json:"category"`
	AmountCents     int64               `bson:"amount_cents" json:"amount_cents"`
	VATCents        int64               `bson:"vat_cents" json:"vat_cents"`
	ReceiptFileIDs  []string            `bson:"receipt_file_ids" json:"receipt_file_ids"`
	Status          string              `bson:"status" json:"status"`
	ApprovedBy      string              `bson:"approved_by,omitempty" json:"approved_by,omitempty"`
	DecisionComment string              `bson:"decision_comment,omitempty" json:"decision_comment,omitempty"`
	PaidCents       int64               `bson:"paid_cents" json:"paid_cents"`
	CreatedAt       time.Time           `bson:"created_at" json:"created_at"`
	UpdatedAt       time.Time           `bson:"updated_at" json:"updated_at"`
	SubmittedAt     *time.Time          `bson:"submitted_at,omitempty" json:"submitted_at,omitempty"`
	DecidedAt       *time.Time          `bson:"decided_at,omitempty" json:"decided_at,omitempty"`
	DeletedAt       *time.Time          `bson:"deleted_at" json:"-"`
	Capabilities    access.Capabilities `bson:"-" json:"capabilities,omitempty"`
}

// ARN returns the identifier of e.
func (e Expense) ARN() arn.ARN { return access.ARN(access.TypeExpense, e.SiteID, e.ID) }

// Parents returns the authz parents of e.
func (e Expense) Parents() []arn.ARN { return access.Parents(e.SiteID, e.ProjectID) }

// Editable reports whether the requester may still change e (and its receipts).
func (e Expense) Editable() bool { return e.Status == StatusDraft || e.Status == StatusSubmitted }

// Committed reports whether e counts in budget consumption.
func (e Expense) Committed() bool { return e.Status == StatusApproved || e.Status == StatusReimbursed }

// MemberCode is the auxiliary account of a member in the journal (pseudonymous).
func MemberCode(userID string) string {
	id := strings.ReplaceAll(userID, "-", "")
	return "M" + strings.ToUpper(id[:min(8, len(id))])
}

// Input holds the editable fields of a claim.
type Input struct {
	SiteID         string   `json:"site_id"`
	ProjectID      string   `json:"project_id"`
	BudgetID       string   `json:"budget_id"`
	Title          string   `json:"title"`
	Date           string   `json:"date"`
	Category       string   `json:"category"`
	AmountCents    int64    `json:"amount_cents"`
	VATCents       int64    `json:"vat_cents"`
	ReceiptFileIDs []string `json:"receipt_file_ids"`
}

func (e *Expense) apply(in Input, today string) error {
	f := map[string]string{}
	in.Title = strings.TrimSpace(in.Title)
	check := func(ok bool, key, reason string) {
		if !ok {
			f[key] = reason
		}
	}
	check(access.ValidSite(in.SiteID), "site_id", "invalid")
	check(in.ProjectID == "" || ids.Valid(in.ProjectID), "project_id", "invalid")
	check(in.BudgetID == "" || ids.Valid(in.BudgetID), "budget_id", "invalid")
	check(in.Title != "" && len([]rune(in.Title)) <= 200, "title", "required")
	check(invoice.ValidDate(in.Date) && in.Date <= today, "date", "date")
	check(slices.Contains(settings.ExpenseCategories, in.Category), "category", "oneof")
	check(in.AmountCents > 0 && in.AmountCents <= 10_000_000, "amount_cents", "range")
	check(in.VATCents >= 0 && in.VATCents < in.AmountCents, "vat_cents", "range")
	check(len(in.ReceiptFileIDs) <= MaxReceipts, "receipt_file_ids", "max")
	for _, id := range in.ReceiptFileIDs {
		check(ids.Valid(id), "receipt_file_ids", "invalid")
	}
	if len(f) > 0 {
		return problem.Validation(f)
	}
	if in.ReceiptFileIDs == nil {
		in.ReceiptFileIDs = []string{}
	}
	e.SiteID, e.ProjectID, e.BudgetID, e.Title, e.Date = in.SiteID, in.ProjectID, in.BudgetID, in.Title, in.Date
	e.Category, e.AmountCents, e.VATCents, e.ReceiptFileIDs = in.Category, in.AmountCents, in.VATCents, in.ReceiptFileIDs
	return nil
}

// Data is the payload of the finance.expense events.
type Data struct {
	ExpenseID   string `json:"expense_id"`
	SiteID      string `json:"site_id"`
	ProjectID   string `json:"project_id,omitempty"`
	BudgetID    string `json:"budget_id,omitempty"`
	RequesterID string `json:"requester_id"`
	Status      string `json:"status"`
	AmountCents int64  `json:"amount_cents"`
	PaidCents   int64  `json:"paid_cents"`
}

func dataOf(e Expense) Data {
	return Data{ExpenseID: e.ID, SiteID: e.SiteID, ProjectID: e.ProjectID, BudgetID: e.BudgetID, RequesterID: e.RequesterID,
		Status: e.Status, AmountCents: e.AmountCents, PaidCents: e.PaidCents}
}
