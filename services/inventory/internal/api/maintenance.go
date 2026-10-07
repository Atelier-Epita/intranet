package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/maintenance"
)

func (h *Handler) registerMaintenance(g *gin.RouterGroup) {
	g.GET("/maintenance/plans", h.listPlans)
	g.POST("/maintenance/plans", h.createPlan)
	g.GET("/maintenance/plans/:id", h.getPlan)
	g.PATCH("/maintenance/plans/:id", h.updatePlan)
	g.DELETE("/maintenance/plans/:id", h.deletePlan)
	g.GET("/maintenance/tasks", h.listTasks)
	g.POST("/maintenance/tasks/:id/complete", h.completeTask)
}

type maintenanceQuery struct {
	Site     string `form:"site" binding:"max=64"`
	Item     string `form:"item" binding:"max=64"`
	Assignee string `form:"assignee" binding:"max=64"`
}

func (h *Handler) maintenanceFilter(c *gin.Context) (maintenance.Filter, bool) {
	var q maintenanceQuery
	if !httpx.BindQuery(c, &q) {
		return maintenance.Filter{}, false
	}
	f := maintenance.Filter{Site: q.Site, ItemID: q.Item, Assignee: q.Assignee}
	var ok bool
	f.Scope, ok = h.scope(c, PermRead)
	return f, ok
}

func (h *Handler) listPlans(c *gin.Context) {
	p, after, ok := params(c)
	if !ok {
		return
	}
	if f, ok := h.maintenanceFilter(c); ok {
		ps, err := h.Maintenance.List(c.Request.Context(), f, after, p.Limit+1)
		respond(c, ps, err, p.Limit, func(pl maintenance.Plan) string { return pl.ID })
	}
}

func (h *Handler) listTasks(c *gin.Context) {
	p, after, ok := params(c)
	if !ok {
		return
	}
	if f, ok := h.maintenanceFilter(c); ok {
		ts, err := h.Maintenance.Tasks(c.Request.Context(), f, after, p.Limit+1)
		respond(c, ts, err, p.Limit, func(t maintenance.TaskView) string { return t.ID })
	}
}

func (h *Handler) createPlan(c *gin.Context) {
	var in maintenance.Input
	if !httpx.BindJSON(c, &in) {
		return
	}
	ctx := c.Request.Context()
	it, err := h.Items.Load(ctx, in.ItemID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if h.check(c, PermMaintenance, maintenance.ARN(it.SiteID, arn.Wildcard), siteParent(it.SiteID)) {
		reply[maintenance.Plan](c, http.StatusCreated)(h.Maintenance.Create(ctx, in))
	}
}

// loadPlan loads :id; manage requires inventory.maintenance.manage, otherwise item read access.
func (h *Handler) loadPlan(c *gin.Context, manage bool) (maintenance.Plan, bool) {
	pl, err := h.Maintenance.Load(c.Request.Context(), c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return pl, false
	}
	if manage {
		return pl, h.check(c, PermMaintenance, maintenance.ARN(pl.SiteID, pl.ID), siteParent(pl.SiteID))
	}
	return pl, h.check(c, PermRead, item.ARN(pl.SiteID, pl.ItemID), item.Parents(pl.SiteID, pl.ProjectID)...)
}

func (h *Handler) getPlan(c *gin.Context) {
	if pl, ok := h.loadPlan(c, false); ok {
		c.JSON(http.StatusOK, pl)
	}
}

func (h *Handler) updatePlan(c *gin.Context) {
	var p maintenance.Patch
	if !httpx.BindJSON(c, &p) {
		return
	}
	if pl, ok := h.loadPlan(c, true); ok {
		reply[maintenance.Plan](c, http.StatusOK)(h.Maintenance.Update(c.Request.Context(), pl.ID, p))
	}
}

func (h *Handler) deletePlan(c *gin.Context) {
	pl, ok := h.loadPlan(c, true)
	if !ok {
		return
	}
	if err := h.Maintenance.Delete(c.Request.Context(), pl.ID); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type completeBody struct {
	Notes string `json:"notes" binding:"max=4000"`
}

func (h *Handler) completeTask(c *gin.Context) {
	var b completeBody
	if c.Request.ContentLength != 0 && !httpx.BindJSON(c, &b) {
		return
	}
	ctx := c.Request.Context()
	pl, err := h.Maintenance.PlanOfTask(ctx, c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if h.check(c, PermMaintenance, maintenance.ARN(pl.SiteID, pl.ID), siteParent(pl.SiteID)) {
		reply[maintenance.Plan](c, http.StatusOK)(h.Maintenance.Complete(ctx, c.Param("id"), b.Notes))
	}
}
