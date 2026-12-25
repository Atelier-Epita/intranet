package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
)

func (h *Handler) registerItems(g *gin.RouterGroup) {
	g.GET("/label-templates", h.labelTemplates)
	g.GET("/items", h.listItems)
	g.POST("/items", h.createItem)
	g.POST("/items/bulk", h.bulk)
	g.GET("/items/export.csv", h.exportItems)
	g.POST("/items/import", h.importItems)
	g.GET("/consumables/export.csv", h.exportConsumables)
	g.POST("/consumables/import", h.importConsumables)
	g.GET("/items/:id", h.getItem)
	g.PATCH("/items/:id", h.updateItem)
	g.PUT("/items/:id/status", h.setStatus)
	g.POST("/items/:id/move", h.moveItem)
	g.DELETE("/items/:id", h.deleteItem)
	g.POST("/items/:id/restore", h.restoreItem)
	g.GET("/items/:id/history", h.itemHistory)
	g.GET("/items/:id/movements", h.listMovements)
	g.POST("/items/:id/movements", h.addMovement)
	g.GET("/items/:id/label.svg", h.labelSVG)
	g.POST("/items/:id/print-label", h.printLabel)
}

type itemQuery struct {
	Sort           string `form:"sort" binding:"max=32"`
	Query          string `form:"q" binding:"max=128"`
	Site           string `form:"site" binding:"max=64"`
	Location       string `form:"location" binding:"max=64"`
	Kind           string `form:"kind" binding:"omitempty,oneof=tool consumable machine"`
	Status         string `form:"status" binding:"max=32"`
	Category       string `form:"category" binding:"max=64"`
	Tag            string `form:"tag" binding:"max=40"`
	Project        string `form:"project" binding:"max=64"`
	LowStock       bool   `form:"low_stock"`
	IncludeDeleted bool   `form:"include_deleted"`
}

// itemFilter builds the filter of a list or export request, restricted to the caller's scope.
func (h *Handler) itemFilter(c *gin.Context, kinds ...string) (item.Filter, bool) {
	var q itemQuery
	if !httpx.BindQuery(c, &q) {
		return item.Filter{}, false
	}
	f := item.Filter{Sort: q.Sort, Query: q.Query, Site: q.Site, Location: q.Location, Status: q.Status, Category: q.Category,
		Tag: q.Tag, Project: q.Project, LowStock: q.LowStock, IncludeDeleted: q.IncludeDeleted, Kinds: kinds}
	if q.Kind != "" {
		f.Kinds = []string{q.Kind}
	}
	var ok bool
	if f.Scope, ok = h.scope(c, PermRead); !ok {
		return f, false
	}
	if q.IncludeDeleted && !h.check(c, PermReadAll, item.ARN(arn.Wildcard, arn.Wildcard)) {
		return f, false
	}
	return f, true
}

func (h *Handler) listItems(c *gin.Context) {
	p, err := pagination.Parse(c.Query("limit"), c.Query("cursor"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	f, ok := h.itemFilter(c)
	if !ok {
		return
	}
	v, ok := h.sees(c)
	if !ok {
		return
	}
	if f.Sort == item.RecentUsage {
		items, err := h.Items.ListRecent(c.Request.Context(), f, p.After, p.Limit+1)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		c.JSON(http.StatusOK, pagination.NewPage(v.items(items), p.Limit, item.RecentCursor))
		return
	}
	if p.After != nil && p.After.Key != "" && p.After.Sort == "" {
		httpx.Fail(c, problem.BadRequest("invalid_cursor", "cursor does not match the sort order"))
		return
	}
	limit, after, order, ok := httpx.SortParams(c, item.Sorts)
	if !ok {
		return
	}
	f.Order = order
	items, err := h.Items.List(c.Request.Context(), f, after, limit+1)
	httpx.WriteSorted(c, v.items(items), err, limit, order, func(it item.Item) string { return it.ID })
}

func (h *Handler) createItem(c *gin.Context) {
	var in item.Input
	if !httpx.BindJSON(c, &in) {
		return
	}
	ctx := c.Request.Context()
	it, err := h.Items.Prepare(ctx, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if h.check(c, PermCreate, it.ARN(), it.Parents()...) {
		h.replyItem(c, http.StatusCreated)(h.Items.Insert(ctx, it))
	}
}

func (h *Handler) getItem(c *gin.Context) {
	if it, v, ok := h.readItem(c); ok {
		c.JSON(http.StatusOK, v.item(it))
	}
}

func (h *Handler) updateItem(c *gin.Context) {
	var p item.Patch
	if !httpx.BindJSON(c, &p) {
		return
	}
	it, ok := h.loadItem(c, PermUpdate)
	if !ok {
		return
	}
	if err := h.checkPatch(c.Request.Context(), it, p); err != nil {
		httpx.Fail(c, err)
		return
	}
	h.replyItem(c, http.StatusOK)(h.Items.Update(c.Request.Context(), it.ID, p))
}

// checkProject checks perm on target, a resource of it, when a write names another project than the
// one owning the item.
func (h *Handler) checkProject(ctx context.Context, perm string, target arn.ARN, it item.Item, project string) error {
	if project == "" || project == it.ProjectID || !item.ValidProject(project) {
		return nil
	}
	return h.Authz.Check(ctx, perm, target, item.Parents(it.SiteID, project)...)
}

// checkPatch checks the project an update gives the item to, or the site when it leaves its project for
// the common inventory.
func (h *Handler) checkPatch(ctx context.Context, it item.Item, p item.Patch) error {
	if p.ProjectID == nil {
		return nil
	}
	if *p.ProjectID == "" && it.ProjectID != "" {
		return h.Authz.Check(ctx, PermUpdate, it.ARN(), item.Parents(it.SiteID, "")...)
	}
	return h.checkProject(ctx, PermUpdate, it.ARN(), it, *p.ProjectID)
}

// checkMove requires the creation permission on the site an item moves to.
func (h *Handler) checkMove(ctx context.Context, it item.Item, site string) error {
	if site == "" || site == it.SiteID || !arn.ValidSlug(site) {
		return nil
	}
	return h.Authz.Check(ctx, PermCreate, item.ARN(site, it.ID), item.Parents(site, it.ProjectID)...)
}

type statusBody struct {
	Status string `json:"status" binding:"required,max=32"`
	Reason string `json:"reason" binding:"max=500"`
}

func (h *Handler) setStatus(c *gin.Context) {
	var b statusBody
	if !httpx.BindJSON(c, &b) {
		return
	}
	if it, ok := h.loadItem(c, PermUpdate); ok {
		h.replyItem(c, http.StatusOK)(h.Items.ChangeStatus(c.Request.Context(), it.ID, b.Status, b.Reason))
	}
}

type moveBody struct {
	SiteID     string `json:"site_id" binding:"max=64"`
	LocationID string `json:"location_id" binding:"max=64"`
}

func (h *Handler) moveItem(c *gin.Context) {
	var b moveBody
	if !httpx.BindJSON(c, &b) {
		return
	}
	it, ok := h.loadItem(c, PermUpdate)
	if !ok {
		return
	}
	if err := h.checkMove(c.Request.Context(), it, b.SiteID); err != nil {
		httpx.Fail(c, err)
		return
	}
	h.replyItem(c, http.StatusOK)(h.Items.Move(c.Request.Context(), it.ID, b.SiteID, b.LocationID))
}

// deleteItem soft-deletes; force=true purges immediately and requires admin mode.
func (h *Handler) deleteItem(c *gin.Context) {
	it, ok := h.loadItem(c, PermDelete)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	if c.Query("force") != "true" {
		h.replyItem(c, http.StatusOK)(h.Items.Delete(ctx, it.ID))
		return
	}
	if !principal.FromContext(ctx).AdminMode {
		httpx.Fail(c, problem.Forbidden("admin mode is required").WithCode("admin_mode_required"))
		return
	}
	httpx.NoContent(c, h.Items.Purge(ctx, it.ID, true))
}

func (h *Handler) restoreItem(c *gin.Context) {
	if it, ok := h.loadItem(c, PermDelete); ok {
		h.replyItem(c, http.StatusOK)(h.Items.Restore(c.Request.Context(), it.ID))
	}
}
