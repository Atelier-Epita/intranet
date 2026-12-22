// Package api exposes the finance REST API (/v1/finance) and the files delegate endpoint.
package api

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/budget"
	"github.com/Atelier-Epita/intranet/services/finance/internal/category"
	"github.com/Atelier-Epita/intranet/services/finance/internal/expense"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
	"github.com/Atelier-Epita/intranet/services/finance/internal/purchase"
	"github.com/Atelier-Epita/intranet/services/finance/internal/quote"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Authorizer asks authz for decisions.
type Authorizer interface {
	Check(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) error
	Lookup(ctx context.Context, permission string) (authzclient.Scope, error)
	CheckMany(ctx context.Context, items []authzclient.Item) ([]error, error)
}

// Handler serves the API.
type Handler struct {
	Store      *store.Store
	Settings   *settings.Service
	Customers  *party.Service
	Suppliers  *party.Service
	Quotes     *quote.Service
	Invoices   *invoice.Service
	Payments   *payment.Service
	Categories *category.Service
	Purchases  *purchase.Service
	Expenses   *expense.Service
	Budgets    *budget.Service
	Authz      Authorizer
}

// Register mounts the routes under /v1/finance and the internal ones under /internal/v1.
func (h *Handler) Register(r gin.IRouter) {
	g := r.Group("/v1/finance", principal.RequireAuth(), h.cacheDecisions)
	g.GET("/settings", h.getSettings)
	g.PUT("/settings", h.putSettings)
	h.registerParties(g.Group("/customers"), h.Customers)
	h.registerParties(g.Group("/suppliers"), h.Suppliers)
	h.registerQuotes(g.Group("/quotes"))
	h.registerInvoices(g.Group("/invoices"))
	h.registerPayments(g)
	h.registerPurchases(g.Group("/purchases"))
	h.registerExpenses(g.Group("/expenses"))
	h.registerBudgets(g.Group("/budgets"))
	g.GET("/summary", h.summary)
	g.GET("/summary/charts", h.charts)
	g.GET("/journal", h.journal)
	g.GET("/exports/fec", h.fec)
	r.Group("/internal/v1", principal.RequireAuth()).POST("/attachments/authorize", h.authorizeAttachment)
}

// params parses the pagination query parameters; after is the last ID seen.
func params(c *gin.Context) (pagination.Params, string, bool) {
	p, err := pagination.Parse(c.Query("limit"), c.Query("cursor"))
	if err != nil {
		httpx.Fail(c, err)
		return p, "", false
	}
	after := ""
	if p.After != nil {
		after = p.After.ID
	}
	return p, after, true
}

// page writes a page of items fetched with limit+1.
func page[T any](c *gin.Context, items []T, limit int, id func(T) string) {
	c.JSON(http.StatusOK, pagination.NewPage(items, limit, func(v T) pagination.Cursor { return pagination.Cursor{ID: id(v)} }))
}

// respond writes v with status, or fails with err.
func respond(c *gin.Context, status int, v any, err error) {
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(status, v)
}

// uid returns the user behind the caller, API keys included: it attributes documents and forbids
// self-approval. It never grants access alone, see owns.
func uid(ctx context.Context) string { return principal.FromContext(ctx).UserID() }

// session returns the signed-in user, "" for API keys.
func session(ctx context.Context) string { return principal.FromContext(ctx).SessionUserID() }

// owns reports whether the caller may act as the requester of a document: the signed-in requester,
// or one of their API keys holding perm (the permission to make such requests) on it.
func (h *Handler) owns(ctx context.Context, requester, perm string, target arn.ARN, parents ...arn.ARN) bool {
	if requester == "" || requester != uid(ctx) {
		return false
	}
	return requester == session(ctx) || h.authz(ctx).Check(ctx, perm, target, parents...) == nil
}

func denied(err error) bool {
	s := problem.From(err).Status
	return s == http.StatusForbidden || s == http.StatusUnauthorized
}

// hidden turns a denial into a not found problem (unreadable documents are not disclosed).
func hidden(err error, notFound error) error {
	if err != nil && denied(err) {
		return notFound
	}
	return err
}

// either allows when the first check passes, else returns the second check result.
func either(first, second func() error) error {
	err := first()
	if err == nil || !denied(err) {
		return err
	}
	return second()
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
	respond(c, http.StatusOK, s, err)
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
	respond(c, http.StatusOK, s, err)
}
