// Package api exposes the inventory REST API.
package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/attachment"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/history"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/issue"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/location"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/maintenance"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/sites"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
)

// Permissions (see pkg/catalog).
const (
	PermRead           = "inventory.item.read"
	PermCreate         = "inventory.item.create"
	PermUpdate         = "inventory.item.update"
	PermReadCost       = "inventory.item.read_cost"
	PermDelete         = "inventory.item.delete"
	PermReadAll        = "inventory.item.read_all"
	PermLocationRead   = "inventory.location.read"
	PermLocationCreate = "inventory.location.create"
	PermLocationUpdate = "inventory.location.update"
	PermLocationDelete = "inventory.location.delete"
	PermStockAdjust    = "inventory.stock.adjust"
	PermStockReserve   = "inventory.stock.reserve"
	PermMaintenance    = "inventory.maintenance.manage"
	PermIssueReport    = "inventory.issue.report"
	PermIssueHandle    = "inventory.issue.handle"
	PermLabelPrint     = "inventory.label.print"
)

// Handler serves the API.
type Handler struct {
	Items       *item.Service
	Locations   *location.Service
	Sites       *sites.Service
	Maintenance *maintenance.Service
	Issues      *issue.Service
	History     *history.Service
	Authz       authzclient.Authorizer
}

// Register mounts routes under /v1/inventory and the internal routes under /internal/v1.
func (h *Handler) Register(r gin.IRouter) {
	attachment.Register(r, store.Service, h.authorizeAttachment)
	g := r.Group("/v1/inventory", principal.RequireAuth())
	h.registerItems(g)
	h.registerReservations(g)
	h.registerLocations(g)
	h.registerMaintenance(g)
	h.registerIssues(g)
	h.registerOwn(g.Group("/me", principal.RequireUser()))
	g.GET("/sites/:site/settings", h.getSettings)
	g.PUT("/sites/:site/settings", h.putSettings)
	g.GET("/projects/:id/costs", h.projectCosts)
	g.GET("/resolve/:code", h.resolve)
}

// reply returns a function writing (value, error) results.
func reply[T any](c *gin.Context, status int) func(T, error) {
	return func(v T, err error) { httpx.Write(c, status, v, err) }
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
	return h.loadItemAs(c, perm, item.ARN)
}

// loadItemAs loads the item :id and checks perm on the resource of it named by target (its stock, its
// label).
func (h *Handler) loadItemAs(c *gin.Context, perm string, target func(site, id string) arn.ARN) (item.Item, bool) {
	it, err := h.Items.Load(c.Request.Context(), c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return it, false
	}
	return it, h.check(c, perm, target(it.SiteID, it.ID), it.Parents()...)
}

// validSiteParam fails the request when :site is malformed.
func validSiteParam(c *gin.Context) (string, bool) {
	site := c.Param("site")
	if !arn.ValidSlug(site) {
		httpx.Fail(c, problem.Validation(map[string]string{"site": "site"}))
		return site, false
	}
	return site, true
}

func (h *Handler) getSettings(c *gin.Context) {
	site, ok := validSiteParam(c)
	if !ok || !h.check(c, PermRead, sites.ARN(site), arn.Site(site)) {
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
	if !ok || !httpx.BindJSON(c, &b) || !h.check(c, PermUpdate, sites.ARN(site), arn.Site(site)) {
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
	v, ok := h.sees(c)
	if !ok {
		return
	}
	costs, err := h.Items.ProjectCosts(c.Request.Context(), pid, s)
	for i, l := range costs.Lines {
		if !covers(v.costs, l.SiteID, pid, l.ItemID) {
			costs.Lines[i].Cost = nil // it gives the unit cost
		}
	}
	httpx.Write(c, http.StatusOK, costs, err)
}

func (h *Handler) resolve(c *gin.Context) {
	it, err := h.Items.ByCode(c.Request.Context(), c.Param("code"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if !h.check(c, PermRead, it.ARN(), it.Parents()...) {
		return
	}
	if v, ok := h.sees(c); ok {
		c.JSON(http.StatusOK, v.item(it))
	}
}
