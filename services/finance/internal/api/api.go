// Package api exposes the finance REST API (/v1/finance) and the files delegate endpoint.
package api

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/budget"
	"github.com/Atelier-Epita/intranet/services/finance/internal/category"
	"github.com/Atelier-Epita/intranet/services/finance/internal/einvoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/expense"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
	"github.com/Atelier-Epita/intranet/services/finance/internal/purchase"
	"github.com/Atelier-Epita/intranet/services/finance/internal/quote"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
	"github.com/Atelier-Epita/intranet/services/finance/internal/template"
)

// Authorizer asks authz for decisions.
type Authorizer interface {
	authzclient.Authorizer
	CheckMany(ctx context.Context, items []authzclient.Item) ([]error, error)
}

// Handler serves the API.
type Handler struct {
	Store      *store.Store
	Settings   *settings.Service
	Customers  *party.Service
	Suppliers  *party.Service
	Quotes     *quote.Service
	Templates  *template.Service
	Invoices   *invoice.Service
	Payments   *payment.Service
	Categories *category.Service
	Purchases  *purchase.Service
	Expenses   *expense.Service
	Budgets    *budget.Service
	EInvoicing *einvoice.Service
	Authz      Authorizer
}

// Register mounts the routes under /v1/finance and the attachment delegate.
func (h *Handler) Register(r gin.IRouter) {
	g := r.Group("/v1/finance", principal.RequireAuth(), h.cacheDecisions)
	g.GET("/settings", h.getSettings)
	g.PUT("/settings", h.putSettings)
	h.registerParties(g.Group("/customers"), h.Customers)
	g.GET("/me/customers", principal.RequireUser(), h.myCustomers)
	h.registerParties(g.Group("/suppliers"), h.Suppliers)
	h.registerQuotes(g.Group("/quotes"))
	h.registerTemplates(g.Group("/quote-templates"))
	h.registerInvoices(g.Group("/invoices"))
	h.registerReceived(g.Group("/received-invoices"))
	g.GET("/e-invoicing", h.platformStatus)
	h.registerPayments(g)
	h.registerPurchases(g.Group("/purchases"))
	h.registerExpenses(g.Group("/expenses"))
	h.registerBudgets(g.Group("/budgets"))
	g.GET("/summary", h.summary)
	g.GET("/summary/charts", h.charts)
	g.GET("/journal", h.journal)
	g.GET("/journal/closing", h.closing)
	g.POST("/journal/closing", h.closeYear)
	g.GET("/exports/fec", h.fec)
	h.registerAttachments(r)
}

// session returns the signed-in user, "" for API keys.
func session(ctx context.Context) string { return principal.FromContext(ctx).SessionUserID() }

// owns reports whether the caller may act as the requester of a document: the signed-in requester,
// or one of their API keys holding perm (the permission to make such requests) on it.
func (h *Handler) owns(ctx context.Context, requester, perm string, doc document) bool {
	if requester == "" || requester != principal.FromContext(ctx).UserID() { //nolint:forbidigo // keys also need perm, below
		return false
	}
	return requester == session(ctx) || h.authz(ctx).Check(ctx, perm, doc.ARN(), doc.Parents()...) == nil
}

// hidden turns a denial into a not found problem (unreadable documents are not disclosed).
func hidden(err error, notFound error) error {
	if err != nil && authzclient.Denied(err) {
		return notFound
	}
	return err
}

// audited records the read of sensitive data before it is answered: err is the outcome of the
// read, and the request fails when the record cannot be written.
func (h *Handler) audited(ctx context.Context, err error, rec audit.Record) error {
	if err != nil {
		return err
	}
	if err := h.Store.Enqueue(ctx, docstore.Effects{Audit: []audit.Record{rec}}); err != nil {
		return problem.Unavailable("audit unavailable").Wrap(err)
	}
	return nil
}

// auditSite keeps free text out of audit records: a value that is not a site slug matches no
// document and is recorded as "*".
func auditSite(site string) string {
	if arn.ValidSlug(site) {
		return site
	}
	return arn.Wildcard
}

// reviewed refuses a decision on another version of a document than the one the caller saw.
func reviewed(version, current int64) error {
	if version != current {
		return problem.Conflict("concurrent_modification", "the document changed since it was reviewed, reload it")
	}
	return nil
}

// decision is the body of an approval or a refusal: Version is the reviewed version of the document.
type decision struct {
	Version int64  `json:"version" binding:"required"`
	Comment string `json:"comment" binding:"max=1000"`
}

// mayName requires finance.customer.read to put a customer in a quote or an invoice, whose printout shows
// their identity. known is the customer the document already has.
func (h *Handler) mayName(ctx context.Context, customer, known string) error {
	if customer == "" || customer == known {
		return nil
	}
	return h.authz(ctx).Check(ctx, access.CustomerRead, access.Collection(access.TypeCustomer, arn.Wildcard))
}

// statuses splits a comma-separated status filter (empty items ignored).
func statuses(s string) []string {
	var out []string
	for _, v := range strings.Split(s, ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// siteParam reads a required site query parameter.
func siteParam(c *gin.Context) (string, bool) {
	site := c.Query("site")
	if site == "" || len(site) > 64 {
		httpx.Fail(c, problem.Validation(map[string]string{"site": "required"}))
		return "", false
	}
	return site, true
}

// canReadSettings allows finance.invoice.read holders at site (or organisation) level, and the
// settings writers (settings.organization.update); project-scoped readers are denied.
func (h *Handler) canReadSettings(ctx context.Context) error {
	scope, err := h.Authz.Lookup(ctx, access.InvoiceRead)
	if err != nil {
		return err
	}
	if scope.All || len(scope.Sites) > 0 {
		return nil
	}
	return h.authz(ctx).Check(ctx, access.OrgUpdate, access.OrganizationARN)
}

func (h *Handler) getSettings(c *gin.Context) {
	ctx := c.Request.Context()
	if err := h.canReadSettings(ctx); err != nil {
		httpx.Fail(c, err)
		return
	}
	s, err := h.Settings.Get(ctx)
	err = h.audited(ctx, err, h.Store.Record(ctx, "finance.settings.read", access.OrganizationARN.String())) // IBAN
	httpx.Write(c, http.StatusOK, s, err)
}

func (h *Handler) putSettings(c *gin.Context) {
	var in settings.Settings
	if !httpx.BindJSON(c, &in) {
		return
	}
	ctx := c.Request.Context()
	if err := h.authz(ctx).Check(ctx, access.OrgUpdate, access.OrganizationARN); err != nil {
		httpx.Fail(c, err)
		return
	}
	s, err := h.Settings.Put(ctx, in)
	httpx.Write(c, http.StatusOK, s, err)
}
