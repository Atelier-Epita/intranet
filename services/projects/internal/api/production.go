package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/projects/internal/production"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
)

func listOf[T any](items []T) gin.H { return gin.H{"items": items} }

// authorizeItems allows the owner of p, or the holders of an item permission on its production.
func (h *Handler) authorizeItems(ctx context.Context, perm string, p project.Project) error {
	if p.IsOwner(uid(ctx)) {
		return nil
	}
	return h.Authz.Check(ctx, perm, production.ItemARN(p.SiteID, p.ID), production.Parents(p.SiteID, p.ID)...)
}

func (h *Handler) canItems(perm string) checkFn {
	return func(ctx context.Context, p project.Project) error { return h.authorizeItems(ctx, perm, p) }
}

// overview is the completion dashboard with what the caller may do on the production.
type overview struct {
	production.Overview
	Capabilities map[string]bool `json:"capabilities"`
}

func (h *Handler) overview(c *gin.Context) {
	p, ok := h.load(c, h.canItems(PermItemRead))
	if !ok {
		return
	}
	ctx := c.Request.Context()
	o, err := h.Production.Overview(ctx, p)
	out := overview{Overview: o, Capabilities: map[string]bool{}}
	for name, perm := range itemPerms {
		out.Capabilities[name] = err == nil && h.authorizeItems(ctx, perm, p) == nil
	}
	httpx.Write(c, http.StatusOK, out, err)
}

type itemQuery struct {
	Line   string `form:"line" binding:"omitempty,len=26"`
	Host   string `form:"host" binding:"omitempty,len=26"`
	Parent string `form:"parent" binding:"omitempty,len=26"`
	Status string `form:"status" binding:"omitempty,oneof=todo waiting in_progress done failed cancelled"`
	Kind   string `form:"kind" binding:"omitempty,oneof=unit group option"`
	Roots  bool   `form:"roots"`
	Query  string `form:"q" binding:"max=200"`
}

func (h *Handler) listItems(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
	var q itemQuery
	if !ok || !httpx.BindQuery(c, &q) {
		return
	}
	p, ok := h.load(c, h.canItems(PermItemRead))
	if !ok {
		return
	}
	list, err := h.Production.Items(c.Request.Context(), production.ItemFilter{ProjectID: p.ID, LineID: q.Line, Status: q.Status, Kind: q.Kind,
		HostID: q.Host, ParentID: q.Parent, Roots: q.Roots, Query: q.Query}, after, limit+1)
	var vs []itemView
	if err == nil {
		vs, err = h.itemViews(c, p, list)
	}
	httpx.WritePage(c, vs, err, limit, func(v itemView) string { return v.ID })
}

type taskQuery struct {
	Item       string `form:"item" binding:"omitempty,len=26"`
	Status     string `form:"status" binding:"omitempty,oneof=todo in_progress done failed skipped"`
	Assignee   string `form:"assignee" binding:"omitempty,max=36"`
	OrderLevel bool   `form:"order_level"`
}

func (h *Handler) listTasks(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
	var q taskQuery
	if !ok || !httpx.BindQuery(c, &q) {
		return
	}
	if p, ok := h.load(c, h.canItems(PermItemRead)); ok {
		ts, err := h.Production.Tasks(c.Request.Context(), production.TaskFilter{ProjectID: p.ID, ItemID: q.Item, Status: q.Status,
			Assignee: q.Assignee, OrderLevel: q.OrderLevel}, after, limit+1)
		httpx.WritePage(c, ts, err, limit, func(t production.Task) string { return t.ID })
	}
}

// registerProduction mounts the production of a project.
func (h *Handler) registerProduction(g *gin.RouterGroup) {
	read, update := h.canItems(PermItemRead), h.canItems(PermItemUpdate)
	g.GET("/:id/production", h.overview)
	g.GET("/:id/production/items", h.listItems)
	g.GET("/:id/production/tasks", h.listTasks)
	g.POST("/:id/production/sync", func(c *gin.Context) {
		if p, ok := h.load(c, update); ok {
			res, err := h.Production.Sync(c.Request.Context(), p)
			httpx.Write(c, http.StatusOK, res, err)
		}
	})
	g.POST("/:id/production/status", bind(func(c *gin.Context, in production.StatusInput) {
		if p, ok := h.load(c, h.canItems(PermItemUpdateTask)); ok {
			n, err := h.Production.SetItemStatus(c.Request.Context(), p, in)
			httpx.Write(c, http.StatusOK, gin.H{"changed": n}, err)
		}
	}))
	g.POST("/:id/production/groups", bind(func(c *gin.Context, in production.GroupInput) {
		if p, ok := h.load(c, update); ok {
			it, err := h.Production.Group(c.Request.Context(), p, in)
			h.sendDetail(c, http.StatusCreated, p, it, err)
		}
	}))
	g.POST("/:id/production/labels", bind(func(c *gin.Context, in production.PrintInput) {
		if p, ok := h.load(c, h.canItems(PermItemPrint)); ok {
			n, err := h.Production.Print(c.Request.Context(), p, in)
			httpx.Write(c, http.StatusAccepted, gin.H{"requested": n}, err)
		}
	}))
	g.GET("/:id/production/designs", func(c *gin.Context) {
		if p, ok := h.load(c, read); ok {
			ds, err := h.Production.Designs(c.Request.Context(), p.ID)
			httpx.Write(c, http.StatusOK, listOf(ds), err)
		}
	})
	g.POST("/:id/production/designs", bind(func(c *gin.Context, in production.DesignInput) {
		if p, ok := h.load(c, update); ok {
			ds, err := h.Production.Attach(c.Request.Context(), p, in)
			httpx.Write(c, http.StatusCreated, listOf(ds), err)
		}
	}))
	g.PATCH("/:id/production/designs/:sub", bind(func(c *gin.Context, in production.DesignPatch) {
		if d, ok := h.loadDesign(c, update); ok {
			d, err := h.Production.Rescope(c.Request.Context(), d, in)
			httpx.Write(c, http.StatusOK, d, err)
		}
	}))
	g.DELETE("/:id/production/designs/:sub", func(c *gin.Context) {
		if d, ok := h.loadDesign(c, update); ok {
			httpx.NoContent(c, h.Production.RemoveDesign(c.Request.Context(), d))
		}
	})
}

func (h *Handler) loadDesign(c *gin.Context, check checkFn) (production.Design, bool) {
	p, ok := h.load(c, check)
	if !ok {
		return production.Design{}, false
	}
	d, err := h.Production.Design(c.Request.Context(), p, c.Param("sub"))
	if err != nil {
		httpx.Fail(c, err)
	}
	return d, err == nil
}

// target is an item or a task of a project.
type target interface {
	ARN() arn.ARN
	Parents() []arn.ARN
	Project() string
}
