// Package access holds the finance permissions, resource identifiers and scope filters.
//
// authz maps a permission "finance.<res>.<action>" to the Permify entity "finance_<res>", so a
// check targets either a resource whose type matches the permission resource (with its site and
// project parents, which lets project roles act on their project documents) or a collection
// pattern "atl:finance:<site>:<res>/*", which is evaluated at site level (global permissions).
package access

import (
	"regexp"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
)

// Permissions (see pkg/catalog).
const (
	CustomerRead    = "finance.customer.read"
	CustomerCreate  = "finance.customer.create"
	CustomerUpdate  = "finance.customer.update"
	CustomerDelete  = "finance.customer.delete"
	SupplierRead    = "finance.supplier.read"
	SupplierCreate  = "finance.supplier.create"
	SupplierUpdate  = "finance.supplier.update"
	SupplierDelete  = "finance.supplier.delete"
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
	OrgUpdate       = "settings.organization.update"
)

// Resource types.
const (
	TypeCustomer = "customer"
	TypeSupplier = "supplier"
	TypeQuote    = "quote"
	TypeInvoice  = "invoice"
	TypePayment  = "payment"
	TypePurchase = "purchase"
	TypeExpense  = "expense"
	TypeBudget   = "budget"
	TypeJournal  = "journal"
)

// Capabilities tells which actions the caller may perform on a document (computed per request
// from authz decisions and the document state; never stored).
type Capabilities map[string]bool

// ARN returns the identifier of a finance resource.
func ARN(typ, site, id string) arn.ARN { return arn.New("finance", site, typ, id) }

// Collection returns the pattern covering every resource of a type on a site ("*" for all
// sites); authz evaluates it at site (or organisation) level.
func Collection(typ, site string) arn.ARN { return arn.New("finance", site, typ, arn.Wildcard) }

// SiteARN returns the identifier of a site.
func SiteARN(site string) arn.ARN { return arn.New("settings", site, "site", site) }

// OrganizationARN identifies the organisation settings.
var OrganizationARN = arn.New("settings", arn.Wildcard, "organization", "main")

// ProjectARN returns the identifier of a project.
func ProjectARN(site, id string) arn.ARN { return arn.New("projects", site, "project", id) }

// Parents returns the authz parents of a site-scoped document, optionally linked to a project.
func Parents(site, projectID string) []arn.ARN {
	ps := []arn.ARN{SiteARN(site)}
	if projectID != "" {
		ps = append(ps, ProjectARN(site, projectID))
	}
	return ps
}

var siteRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

// ValidSite reports whether s is a site slug.
func ValidSite(s string) bool { return siteRe.MatchString(s) }

// ScopeFilter returns the filter restricting a site-scoped collection to a Lookup scope; extra
// alternatives (e.g. "documents I requested") are OR-ed. nil means no restriction.
func ScopeFilter(s authzclient.Scope, extra ...bson.D) bson.D {
	if s.All {
		return nil
	}
	or := bson.A{}
	in := func(key string, vs []string) {
		if len(vs) > 0 {
			or = append(or, bson.D{{Key: key, Value: bson.D{{Key: "$in", Value: vs}}}})
		}
	}
	in("site_id", s.Sites)
	in("project_id", s.Projects)
	in("_id", s.IDs)
	for _, e := range extra {
		or = append(or, e)
	}
	if len(or) == 0 {
		return bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: bson.A{}}}}}
	}
	return bson.D{{Key: "$or", Value: or}}
}
