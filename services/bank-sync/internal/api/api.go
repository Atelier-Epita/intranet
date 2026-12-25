// Package api exposes the bank-sync REST API under /v1/bank.
//
// Authorization: accounts are checked with finance.account.read on their ARN
// atl:finance:<site>:account/<id> (Permify entity finance_account) with the site as parent.
// Connections have no Permify entity of their own (finance.account.* maps to finance_account), so
// they are checked at site level: finance.account.read / finance.account.manage on the site ARN
// atl:settings:<site>:site/<site>. finance.account.manage is sensitive (step-up) and every read is
// audited.
package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/bank"
)

// Permissions (see pkg/catalog).
const (
	PermRead   = "finance.account.read"
	PermManage = "finance.account.manage"
)

// Handler serves the API.
type Handler struct {
	Bank  *bank.Service
	Authz authzclient.Authorizer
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
		err = h.Authz.Check(ctx, PermRead, arn.Site(site))
	}
	if err != nil {
		httpx.Fail(c, err)
		return s, false
	}
	return s, true
}

// audited records a sensitive read that succeeded (err is nil); the read fails when it cannot be
// audited.
func (h *Handler) audited(ctx context.Context, err error, rec audit.Record) error {
	if err != nil {
		return err
	}
	if err := h.Bank.Store.Enqueue(ctx, docstore.Effects{Audit: []audit.Record{rec}}); err != nil {
		return problem.Unavailable("audit unavailable").Wrap(err)
	}
	return nil
}

// listRecord is the audit record of a list read, with its filters as references. Anything else than
// a site and IDs is left out: the audit log is immutable and holds no free text.
func (h *Handler) listRecord(ctx context.Context, action, site string, refs map[string]string) audit.Record {
	resource := ""
	if arn.ValidSlug(site) {
		resource = arn.Site(site).String()
	}
	rec := h.Bank.Store.Record(ctx, action, resource)
	for k, v := range refs {
		if ids.Valid(v) {
			rec = rec.WithRef(k, v)
		}
	}
	return rec
}
