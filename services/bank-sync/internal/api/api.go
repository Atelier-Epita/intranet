// Package api exposes the bank-sync REST API under /v1/bank.
//
// Authorization: accounts are checked with finance.account.read on their ARN
// atl:finance:<site>:account/<id> (Permify entity finance_account) with the site as parent.
// Connections have no Permify entity of their own (finance.account.* maps to finance_account), so
// they are checked at site level: finance.account.read / finance.account.manage on the site ARN
// atl:settings:<site>:site/<site>. Both permissions are sensitive (step-up) and every read is audited.
package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/bank"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/store"
)

// Permissions (see pkg/catalog).
const (
	PermRead   = "finance.account.read"
	PermManage = "finance.account.manage"
)

// Authorizer asks authz for decisions.
type Authorizer interface {
	Check(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) error
	Lookup(ctx context.Context, permission string) (authzclient.Scope, error)
}

// Handler serves the API.
type Handler struct {
	Bank  *bank.Service
	Authz Authorizer
}

// Register mounts the routes under /v1/bank.
func (h *Handler) Register(r gin.IRouter) {
	g := r.Group("/v1/bank", principal.RequireAuth())
	g.GET("/connections", h.listConnections)
	g.POST("/connections", h.createConnection)
	g.GET("/connections/:id", h.getConnection)
	g.DELETE("/connections/:id", h.deleteConnection)
	g.GET("/connections/:id/callback", h.callback)
	g.POST("/connections/:id/reconnect", h.reconnect)
	g.POST("/connections/:id/sync", h.sync)
	g.POST("/connections/:id/backfill", h.backfill)
	g.GET("/accounts", h.listAccounts)
	g.GET("/accounts/:id", h.getAccount)
	g.GET("/transactions", h.listTransactions)
}

// params parses the pagination query parameters.
func params(c *gin.Context) (pagination.Params, bool) {
	p, err := pagination.Parse(c.Query("limit"), c.Query("cursor"))
	if err != nil {
		httpx.Fail(c, err)
	}
	return p, err == nil
}

func after(p pagination.Params) string {
	if p.After == nil {
		return ""
	}
	return p.After.ID
}

// page writes a page of items fetched with limit+1.
func page[T any](c *gin.Context, items []T, limit int, cursor func(T) pagination.Cursor) {
	c.JSON(http.StatusOK, pagination.NewPage(items, limit, cursor))
}

// plainDenial reports a plain permission denial (not step-up, admin mode or dependency errors).
func plainDenial(err error) bool {
	p := problem.From(err)
	return p.Status == http.StatusForbidden && p.Code == "forbidden"
}

// readable hides resources the caller may not read (404) but keeps step-up and other errors.
func readable(err, notFound error) error {
	if err != nil && plainDenial(err) {
		return notFound
	}
	return err
}

// scope returns the finance.account.read scope of the caller. An empty scope with a site filter is
// explained by a site check (step-up required, denied).
func (h *Handler) scope(c *gin.Context, site string) (authzclient.Scope, bool) {
	ctx := c.Request.Context()
	s, err := h.Authz.Lookup(ctx, PermRead)
	if err == nil && s.Empty() && site != "" {
		err = h.Authz.Check(ctx, PermRead, bank.SiteARN(site))
	}
	if err != nil {
		httpx.Fail(c, err)
		return s, false
	}
	return s, true
}

// audited enqueues the audit record of a sensitive read; the read fails when it cannot be audited.
func (h *Handler) audited(c *gin.Context, rec audit.Record) bool {
	if err := h.Bank.Store.Audit(c.Request.Context(), rec); err != nil {
		httpx.Fail(c, problem.Unavailable("audit unavailable").Wrap(err))
		return false
	}
	return true
}

// listRecord is the audit record of a list read, with its filters as references.
func listRecord(ctx context.Context, action, site string, refs map[string]string) audit.Record {
	resource := ""
	if site != "" {
		resource = bank.SiteARN(site).String()
	}
	rec := store.Record(ctx, action, resource)
	for k, v := range refs {
		if v != "" {
			rec = rec.WithRef(k, v)
		}
	}
	return rec
}
