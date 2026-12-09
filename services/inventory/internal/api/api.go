// Package api exposes the inventory REST API.
package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/history"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/issue"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/location"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/maintenance"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/sites"
)

// Permissions (see pkg/catalog).
const (
	PermRead           = "inventory.item.read"
	PermCreate         = "inventory.item.create"
	PermUpdate         = "inventory.item.update"
	PermDelete         = "inventory.item.delete"
	PermReadAll        = "inventory.item.read_all"
	PermLocationRead   = "inventory.location.read"
	PermLocationCreate = "inventory.location.create"
	PermLocationUpdate = "inventory.location.update"
	PermLocationDelete = "inventory.location.delete"
	PermStockAdjust    = "inventory.stock.adjust"
	PermMaintenance    = "inventory.maintenance.manage"
	PermIssueReport    = "inventory.issue.report"
	PermIssueHandle    = "inventory.issue.handle"
	PermLabelPrint     = "inventory.label.print"
)

// Authorizer asks authz for decisions.
type Authorizer interface {
	Check(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) error
	Lookup(ctx context.Context, permission string) (authzclient.Scope, error)
}

// Handler serves the API.
type Handler struct {
	Items       *item.Service
	Locations   *location.Service
	Sites       *sites.Service
	Maintenance *maintenance.Service
	Issues      *issue.Service
	History     *history.Service
	Authz       Authorizer
}

// Register mounts routes under /v1/inventory and the internal routes under /internal/v1.
func (h *Handler) Register(r gin.IRouter) {
	h.registerInternal(r)
	g := r.Group("/v1/inventory", principal.RequireAuth())
	h.registerItems(g)
	h.registerReservations(g)
	h.registerLocations(g)
	h.registerMaintenance(g)
	h.registerIssues(g)
	g.GET("/sites/:site/settings", h.getSettings)
	g.PUT("/sites/:site/settings", h.putSettings)
	g.GET("/projects/:id/costs", h.projectCosts)
	g.GET("/resolve/:code", h.resolve)
}

type pageQuery struct {
	Limit  string `form:"limit"`
	Cursor string `form:"cursor"`
}

// params parses pagination; after is the ID cursor ("" for the first page).
func params(c *gin.Context) (pagination.Params, string, bool) {
	var q pageQuery
	_ = c.ShouldBindQuery(&q)
	p, err := pagination.Parse(q.Limit, q.Cursor)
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

// respond writes a page or fails.
func respond[T any](c *gin.Context, items []T, err error, limit int, id func(T) string) {
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, pagination.NewPage(items, limit, func(v T) pagination.Cursor { return pagination.Cursor{ID: id(v)} }))
}

// reply returns a function writing (value, error) results.
func reply[T any](c *gin.Context, status int) func(T, error) {
	return func(v T, err error) {
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		c.JSON(status, v)
	}
}

func (h *Handler) check(c *gin.Context, perm string, target arn.ARN, parents ...arn.ARN) bool {
	if err := h.Authz.Check(c.Request.Context(), perm, target, parents...); err != nil {
		httpx.Fail(c, err)
		return false
	}
	return true
}

// scope returns the lookup scope of perm, failing with 403 when nothing is granted.
func (h *Handler) scope(c *gin.Context, perm string) (authzclient.Scope, bool) {
	s, err := h.Authz.Lookup(c.Request.Context(), perm)
	if err != nil {
		httpx.Fail(c, err)
		return s, false
	}
	if s.Empty() {
		httpx.Fail(c, problem.Forbidden("permission denied"))
		return s, false
	}
	return s, true
}

// loadItem loads :id and checks perm on it.
func (h *Handler) loadItem(c *gin.Context, perm string) (item.Item, bool) {
	it, err := h.Items.Load(c.Request.Context(), c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return it, false
	}
	return it, h.check(c, perm, it.ARN(), it.Parents()...)
}

func siteParent(site string) arn.ARN { return location.SiteParent(site) }

// validSiteParam fails the request when :site is malformed.
func validSiteParam(c *gin.Context) (string, bool) {
	site := c.Param("site")
	if !item.ValidSite(site) {
		httpx.Fail(c, problem.Validation(map[string]string{"site": "site"}))
		return site, false
	}
	return site, true
}

func (h *Handler) getSettings(c *gin.Context) {
	site, ok := validSiteParam(c)
	if !ok || !h.check(c, PermRead, sites.ARN(site), siteParent(site)) {
		return
	}
	reply[sites.Settings](c, http.StatusOK)(h.Sites.Get(c.Request.Context(), site))
}

type settingsBody struct {
	LowStockAlerts *bool `json:"low_stock_alerts" binding:"required"`
}

func (h *Handler) putSettings(c *gin.Context) {
	var b settingsBody
	site, ok := validSiteParam(c)
	if !ok || !httpx.BindJSON(c, &b) || !h.check(c, PermUpdate, sites.ARN(site), siteParent(site)) {
		return
	}
	reply[sites.Settings](c, http.StatusOK)(h.Sites.Put(c.Request.Context(), sites.Settings{SiteID: site, LowStockAlerts: *b.LowStockAlerts}))
}

func (h *Handler) projectCosts(c *gin.Context) {
	pid := c.Param("id")
	if !item.ValidProject(pid) {
		httpx.Fail(c, problem.Validation(map[string]string{"id": "format"}))
		return
	}
	s, ok := h.scope(c, PermRead)
	if !ok {
		return
	}
	reply[item.Costs](c, http.StatusOK)(h.Items.ProjectCosts(c.Request.Context(), pid, s))
}

func (h *Handler) resolve(c *gin.Context) {
	it, err := h.Items.ByCode(c.Request.Context(), c.Param("code"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if h.check(c, PermRead, it.ARN(), it.Parents()...) {
		c.JSON(http.StatusOK, it)
	}
}
