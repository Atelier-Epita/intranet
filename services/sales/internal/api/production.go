package api

import (
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
)

// itemView is an item with its tasks, children and what the caller may do on it.
type itemView struct {
	production.Item
	Tasks        []production.Task `json:"tasks"`
	Children     []itemView        `json:"children,omitempty"`
	Capabilities map[string]bool   `json:"capabilities"`
}

// itemPerms are the permissions reported as capabilities of items.
var itemPerms = map[string]string{
	"update": PermItemUpdate, "update_task": PermItemUpdateTask, "report_failure": PermItemReportFailure, "print": PermItemPrint,
}

func itemAllowed(sc authzclient.Scope, it production.Item) bool {
	return sc.All || slices.Contains(sc.Sites, it.SiteID) || slices.Contains(sc.Projects, it.ProjectID) || slices.Contains(sc.IDs, it.ID)
}

// itemViews decorates items with the caller's capabilities, from one scope lookup per permission.
func (h *Handler) itemViews(c *gin.Context, vs []production.View) ([]itemView, error) {
	scopes := map[string]authzclient.Scope{}
	for name, perm := range itemPerms {
		sc, err := h.Authz.Lookup(c.Request.Context(), perm)
		if err != nil {
			return nil, err
		}
		scopes[name] = sc
	}
	var decorate func(v production.View) itemView
	decorate = func(v production.View) itemView {
		out := itemView{Item: v.Item, Tasks: v.Tasks, Capabilities: map[string]bool{}}
		live := v.Live()
		for name, sc := range scopes {
			out.Capabilities[name] = live && itemAllowed(sc, v.Item)
		}
		for _, k := range v.Children {
			out.Children = append(out.Children, decorate(k))
		}
		return out
	}
	out := make([]itemView, len(vs))
	for i, v := range vs {
		out[i] = decorate(v)
	}
	return out, nil
}

func (h *Handler) sendItem(c *gin.Context, status int, v production.View, err error) {
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	vs, err := h.itemViews(c, []production.View{v})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(status, vs[0])
}

// loadItem loads the item of the path and checks perm on it.
func (h *Handler) loadItem(c *gin.Context, perm string) (production.Item, bool) {
	it, err := h.Production.Item(c.Request.Context(), c.Param("id"))
	if err == nil {
		err = h.Authz.Check(c.Request.Context(), perm, it.ARN(), it.Parents()...)
	}
	if err != nil {
		httpx.Fail(c, err)
		return it, false
	}
	return it, true
}

// loadTask loads the task of the path and checks perm on it.
func (h *Handler) loadTask(c *gin.Context, perm string) (production.Task, bool) {
	t, err := h.Production.Task(c.Request.Context(), c.Param("id"))
	if err == nil {
		err = h.Authz.Check(c.Request.Context(), perm, t.ARN(), t.Parents()...)
	}
	if err != nil {
		httpx.Fail(c, err)
		return t, false
	}
	return t, true
}

// orderItems loads the order of the path and checks an item permission on its production (the
// order must already have its project, so that project roles apply).
func (h *Handler) orderItems(c *gin.Context, perm string) (order.Order, bool) {
	o, err := h.Orders.Load(c.Request.Context(), c.Param("id"))
	if err == nil {
		err = h.Authz.Check(c.Request.Context(), perm, production.ItemARN(o.SiteID, o.ID), production.Parents(o.SiteID, o.ProjectID)...)
	}
	if err != nil {
		httpx.Fail(c, err)
		return o, false
	}
	return o, true
}

type itemQuery struct {
	Order   string `form:"order" binding:"omitempty,len=26"`
	Project string `form:"project" binding:"omitempty,len=26"`
	Line    string `form:"line" binding:"omitempty,len=26"`
	Parent  string `form:"parent" binding:"omitempty,len=26"`
	Status  string `form:"status" binding:"omitempty,max=16"`
	Kind    string `form:"kind" binding:"omitempty,oneof=unit group"`
	Roots   bool   `form:"roots"`
}

func (h *Handler) listItems(c *gin.Context) {
	pg, after, ok := params(c)
	var q itemQuery
	if !ok || !httpx.BindQuery(c, &q) {
		return
	}
	ctx := c.Request.Context()
	scope, err := h.Authz.Lookup(ctx, PermItemRead)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	items, err := h.Production.Items(ctx, production.ItemFilter{Scope: scope, OrderID: q.Order, ProjectID: q.Project, LineID: q.Line,
		ParentID: q.Parent, Status: q.Status, Kind: q.Kind, Roots: q.Roots}, after, pg.Limit+1)
	var vs []itemView
	if err == nil {
		vs, err = h.itemViews(c, items)
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	page(c, vs, pg.Limit, func(v itemView) string { return v.ID })
}

type taskQuery struct {
	Order      string `form:"order" binding:"omitempty,len=26"`
	Item       string `form:"item" binding:"omitempty,len=26"`
	Status     string `form:"status" binding:"omitempty,oneof=todo in_progress done failed skipped"`
	Assignee   string `form:"assignee" binding:"omitempty,max=36"`
	OrderLevel bool   `form:"order_level"`
}

func (h *Handler) listTasks(c *gin.Context) {
	pg, after, ok := params(c)
	var q taskQuery
	if !ok || !httpx.BindQuery(c, &q) {
		return
	}
	ctx := c.Request.Context()
	scope, err := h.Authz.Lookup(ctx, PermItemRead)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	ts, err := h.Production.Tasks(ctx, production.TaskFilter{Scope: scope, OrderID: q.Order, ItemID: q.Item, Status: q.Status,
		Assignee: q.Assignee, OrderLevel: q.OrderLevel}, after, pg.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	page(c, ts, pg.Limit, func(t production.Task) string { return t.ID })
}

func (h *Handler) progress(c *gin.Context) {
	var q struct {
		Order   string `form:"order" binding:"omitempty,len=26"`
		Project string `form:"project" binding:"omitempty,len=26"`
	}
	if !httpx.BindQuery(c, &q) {
		return
	}
	if q.Order == "" && q.Project == "" {
		httpx.Fail(c, problem.Validation(map[string]string{"order": "required"}))
		return
	}
	ctx := c.Request.Context()
	scope, err := h.Authz.Lookup(ctx, PermItemRead)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	p, err := h.Production.Progress(ctx, production.ItemFilter{Scope: scope, OrderID: q.Order, ProjectID: q.Project})
	respond(c, http.StatusOK, p, err)
}

func (h *Handler) registerProduction(g *gin.RouterGroup) {
	g.POST("/orders/:id/project", func(c *gin.Context) {
		if o, ok := h.loadOrder(c, order.PermUpdate); ok {
			o, err := h.Production.CreateProject(c.Request.Context(), o)
			if err == nil {
				h.syncStock(c, o)
			}
			h.sendOrder(c, http.StatusCreated, o, err)
		}
	})
	g.POST("/orders/:id/production/sync", func(c *gin.Context) {
		if o, ok := h.loadOrder(c, order.PermUpdate); ok {
			res, err := h.Production.Sync(c.Request.Context(), o)
			if err == nil {
				h.syncStock(c, o)
			}
			respond(c, http.StatusOK, res, err)
		}
	})
	g.POST("/orders/:id/groups", func(c *gin.Context) {
		var in production.GroupInput
		if !httpx.BindJSON(c, &in) {
			return
		}
		if o, ok := h.orderItems(c, PermItemUpdate); ok {
			it, err := h.Production.Group(c.Request.Context(), o.ID, in)
			if err != nil {
				httpx.Fail(c, err)
				return
			}
			v, err := h.Production.Detail(c.Request.Context(), it)
			h.sendItem(c, http.StatusCreated, v, err)
		}
	})
	g.POST("/orders/:id/labels", func(c *gin.Context) {
		var in production.PrintInput
		if !httpx.BindJSON(c, &in) {
			return
		}
		if o, ok := h.orderItems(c, PermItemPrint); ok {
			n, err := h.Production.Print(c.Request.Context(), o.ID, in)
			respond(c, http.StatusAccepted, gin.H{"requested": n}, err)
		}
	})
	g.GET("/production/progress", h.progress)
	g.GET("/tasks", h.listTasks)
	g.POST("/tasks/:id/status", func(c *gin.Context) {
		var in struct {
			Status  string `json:"status" binding:"required,max=16"`
			Cascade bool   `json:"cascade"`
		}
		if !httpx.BindJSON(c, &in) {
			return
		}
		if t, ok := h.loadTask(c, PermItemUpdateTask); ok {
			ts, err := h.Production.SetStatus(c.Request.Context(), t, in.Status, in.Cascade)
			respond(c, http.StatusOK, gin.H{"items": ts}, err)
		}
	})
	g.PATCH("/tasks/:id", func(c *gin.Context) {
		var in production.TaskPatch
		if !httpx.BindJSON(c, &in) {
			return
		}
		if t, ok := h.loadTask(c, PermItemUpdateTask); ok {
			t, err := h.Production.Update(c.Request.Context(), t, in)
			respond(c, http.StatusOK, t, err)
		}
	})
	h.registerItems(g.Group("/items"))
}

func (h *Handler) registerItems(g *gin.RouterGroup) {
	g.GET("", h.listItems)
	g.GET("/by-code/:code", func(c *gin.Context) {
		v, err := h.Production.Scanned(c.Request.Context(), c.Param("code"))
		if err == nil {
			err = h.Authz.Check(c.Request.Context(), PermItemRead, v.ARN(), v.Parents()...)
		}
		h.sendItem(c, http.StatusOK, v, err)
	})
	g.GET("/:id", func(c *gin.Context) {
		if it, ok := h.loadItem(c, PermItemRead); ok {
			v, err := h.Production.Detail(c.Request.Context(), it)
			h.sendItem(c, http.StatusOK, v, err)
		}
	})
	g.PATCH("/:id", func(c *gin.Context) {
		var in production.ItemPatch
		if !httpx.BindJSON(c, &in) {
			return
		}
		if it, ok := h.loadItem(c, PermItemUpdate); ok {
			it, err := h.Production.UpdateItem(c.Request.Context(), it, in)
			if err != nil {
				httpx.Fail(c, err)
				return
			}
			v, err := h.Production.Detail(c.Request.Context(), it)
			h.sendItem(c, http.StatusOK, v, err)
		}
	})
	g.POST("/:id/ungroup", func(c *gin.Context) {
		if it, ok := h.loadItem(c, PermItemUpdate); ok {
			done(c, h.Production.Ungroup(c.Request.Context(), it))
		}
	})
	g.POST("/:id/tasks", func(c *gin.Context) {
		var in production.TaskInput
		if !httpx.BindJSON(c, &in) {
			return
		}
		if it, ok := h.loadItem(c, PermItemUpdateTask); ok {
			t, err := h.Production.AddTask(c.Request.Context(), it, in)
			respond(c, http.StatusCreated, t, err)
		}
	})
	g.GET("/:id/history", func(c *gin.Context) {
		if it, ok := h.loadItem(c, PermItemRead); ok {
			evs, err := h.Production.History(c.Request.Context(), it)
			respond(c, http.StatusOK, gin.H{"items": evs}, err)
		}
	})
	g.GET("/:id/label.svg", func(c *gin.Context) {
		it, ok := h.loadItem(c, PermItemRead)
		if !ok {
			return
		}
		svg, _, err := h.Production.Label(c.Request.Context(), it, c.Query("template"))
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		c.Header("Cache-Control", "private, no-store")
		c.Data(http.StatusOK, "image/svg+xml", svg)
	})
}
