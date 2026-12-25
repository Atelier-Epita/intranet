// Package access holds the finance permissions, resource identifiers and scope filters.
//
// authz maps a permission "finance.<res>.<action>" to the Permify entity "finance_<res>", so a
// check targets either a resource whose type matches the permission resource (with its site and
// project parents, which lets project roles act on their project documents) or a collection
// pattern "atl:finance:<site>:<res>/*", which is evaluated at site level (global permissions).
package access

import (
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
)

// Permissions (see pkg/catalog).
const (
	CustomerRead    = "finance.customer.read"
	QuoteRead       = "finance.quote.read"
	QuoteCreate     = "finance.quote.create"
	QuoteUpdate     = "finance.quote.update"
	QuoteDelete     = "finance.quote.delete"
	InvoiceRead     = "finance.invoice.read"
	InvoiceCreate   = "finance.invoice.create"
	InvoiceUpdate   = "finance.invoice.update"
	InvoiceDelete   = "finance.invoice.delete"
	InvoiceIssue    = "finance.invoice.issue"
	InvoiceImport   = "finance.invoice.import"
	PaymentRead     = "finance.payment.read"
	PaymentRecord   = "finance.payment.record"
	PaymentImport   = "finance.payment.import"
	PaymentConfirm  = "finance.payment.confirm"
	PurchaseRequest = "finance.purchase.request"
	PurchaseRead    = "finance.purchase.read"
	PurchaseApprove = "finance.purchase.approve"
	ExpenseSubmit   = "finance.expense.submit"
	ExpenseApprove  = "finance.expense.approve"
	BudgetManage    = "finance.budget.manage"
	ExportRun       = "finance.export.run"
	JournalClose    = "finance.journal.close"
	ReceivedRead    = "finance.received_invoice.read"
	ReceivedProcess = "finance.received_invoice.process"
	TemplateManage  = "finance.template.manage"
	OrgUpdate       = "settings.organization.update"
)

// Resource types.
const (
	TypeCustomer = "customer"
	TypeQuote    = "quote"
	TypeInvoice  = "invoice"
	TypePayment  = "payment"
	TypePurchase = "purchase"
	TypeExpense  = "expense"
	TypeBudget   = "budget"
	TypeJournal  = "journal"
	TypeTemplate = "template"
	TypeReceived = "received_invoice"
)

// Capabilities tells which actions the caller may perform on a document (computed per request
// from authz decisions and the document state; never stored).
type Capabilities map[string]bool

// ARN returns the identifier of a finance resource.
func ARN(typ, site, id string) arn.ARN { return arn.New("finance", site, typ, id) }

// Collection returns the pattern covering every resource of a type on a site ("*" for all
// sites); authz evaluates it at site (or organisation) level.
func Collection(typ, site string) arn.ARN { return arn.New("finance", site, typ, arn.Wildcard) }

// OrganizationARN identifies the organisation settings.
var OrganizationARN = arn.New("settings", arn.Wildcard, "organization", "main")

// Parents returns the authz parents of a site-scoped document, optionally linked to a project.
func Parents(site, projectID string) []arn.ARN {
	ps := []arn.ARN{arn.Site(site)}
	if projectID != "" {
		ps = append(ps, arn.Project(site, projectID))
	}
	return ps
}

// ScopeFilter returns the filter restricting a site-scoped collection to a Lookup scope; extra
// alternatives (e.g. "documents I requested") are OR-ed. nil means no restriction.
func ScopeFilter(s authzclient.Scope, extra ...bson.D) bson.D {
	if s.All {
		return nil
	}
	or := bson.A{}
	for _, in := range []struct {
		key    string
		values []string
	}{{"site_id", s.Sites}, {"project_id", s.Projects}, {"_id", s.IDs}} {
		if len(in.values) > 0 {
			or = append(or, bson.D{{Key: in.key, Value: bson.D{{Key: "$in", Value: in.values}}}})
		}
	}
	for _, e := range extra {
		or = append(or, e)
	}
	if len(or) == 0 {
		return bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: bson.A{}}}}}
	}
	return bson.D{{Key: "$or", Value: or}}
}

// OwnFilter restricts a collection to the documents of user (whose ID is in field): only theirs
// when mine is set, otherwise theirs and those of the Lookup scope.
func OwnFilter(s authzclient.Scope, field, user string, mine bool) bson.D {
	own := bson.D{{Key: field, Value: user}}
	switch {
	case mine:
		return own
	case user == "":
		return ScopeFilter(s)
	}
	return ScopeFilter(s, own)
}
