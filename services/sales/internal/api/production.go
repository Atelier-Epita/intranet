package api

import (
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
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
	var vs []itemView
	if err == nil {
		vs, err = h.itemViews(c, []production.View{v})
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(status, vs[0])
}

// sendDetail answers it with its tasks and children.
func (h *Handler) sendDetail(c *gin.Context, status int, it production.Item, err error) {
	var v production.View
	if err == nil {
		v, err = h.Production.Detail(c.Request.Context(), it)
	}
	h.sendItem(c, status, v, err)
}

// loadItem loads the item of the path and checks perm on it.
func (h *Handler) loadItem(c *gin.Context, perm string) (production.Item, bool) {
	it, err := h.Production.Item(c.Request.Context(), c.Param("id"))
	return loaded(h, c, perm, it, err)
}

// loadTask loads the task of the path and checks perm on it.
func (h *Handler) loadTask(c *gin.Context, perm string) (production.Task, bool) {
	t, err := h.Production.Task(c.Request.Context(), c.Param("id"))
	return loaded(h, c, perm, t, err)
}

// orderProduction is the target of the item permissions on the whole production of an order.
type orderProduction struct{ site, order, project string }

func (o orderProduction) ARN() arn.ARN       { return production.ItemARN(o.site, o.order) }
func (o orderProduction) Parents() []arn.ARN { return production.Parents(o.site, o.project) }

// orderItems loads the order of the path and checks an item permission on its production (the
// order must already have its project, so that project roles apply).
func (h *Handler) orderItems(c *gin.Context, perm string) (order.Order, bool) {
	o, err := h.Orders.Load(c.Request.Context(), c.Param("id"))
	_, ok := loaded(h, c, perm, orderProduction{o.SiteID, o.ID, o.ProjectID}, err)
	return o, ok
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
	limit, after, ok := httpx.PageParams(c)
	var q itemQuery
	if !ok || !httpx.BindQuery(c, &q) {
		return
	}
	scope, err := h.Authz.Lookup(c.Request.Context(), PermItemRead)
	var list []production.View
	if err == nil {
		list, err = h.Production.Items(c.Request.Context(), production.ItemFilter{Scope: scope, OrderID: q.Order, ProjectID: q.Project,
			LineID: q.Line, ParentID: q.Parent, Status: q.Status, Kind: q.Kind, Roots: q.Roots}, after, limit+1)
	}
	var vs []itemView
	if err == nil {
		vs, err = h.itemViews(c, list)
	}
	httpx.WritePage(c, vs, err, limit, func(v itemView) string { return v.ID })
}

type taskQuery struct {
	Order      string `form:"order" binding:"omitempty,len=26"`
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
	scope, err := h.Authz.Lookup(c.Request.Context(), PermItemRead)
	var ts []production.Task
	if err == nil {
		ts, err = h.Production.Tasks(c.Request.Context(), production.TaskFilter{Scope: scope, OrderID: q.Order, ItemID: q.Item,
			Status: q.Status, Assignee: q.Assignee, OrderLevel: q.OrderLevel}, after, limit+1)
	}
	httpx.WritePage(c, ts, err, limit, func(t production.Task) string { return t.ID })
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
	scope, err := h.Authz.Lookup(c.Request.Context(), PermItemRead)
	var p production.Progress
	if err == nil {
		p, err = h.Production.Progress(c.Request.Context(), scope, q.Order, q.Project)
	}
	httpx.Write(c, http.StatusOK, p, err)
}

type taskStatusInput struct {
	Status  string `json:"status" binding:"required,max=16"`
	Cascade bool   `json:"cascade"`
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
			httpx.Write(c, http.StatusOK, res, err)
		}
	})
	g.POST("/orders/:id/groups", bind(func(c *gin.Context, in production.GroupInput) {
		if o, ok := h.orderItems(c, PermItemUpdate); ok {
			it, err := h.Production.Group(c.Request.Context(), o.ID, in)
			h.sendDetail(c, http.StatusCreated, it, err)
		}
	}))
	g.POST("/orders/:id/labels", bind(func(c *gin.Context, in production.PrintInput) {
		if o, ok := h.orderItems(c, PermItemPrint); ok {
			n, err := h.Production.Print(c.Request.Context(), o.ID, in)
			httpx.Write(c, http.StatusAccepted, gin.H{"requested": n}, err)
		}
	}))
	g.GET("/production/progress", h.progress)
	g.GET("/tasks", h.listTasks)
	g.POST("/tasks/:id/status", bind(func(c *gin.Context, in taskStatusInput) {
		if t, ok := h.loadTask(c, PermItemUpdateTask); ok {
			ts, err := h.Production.SetStatus(c.Request.Context(), t, in.Status, in.Cascade)
			httpx.Write(c, http.StatusOK, listOf(ts), err)
		}
	}))
	g.PATCH("/tasks/:id", bind(func(c *gin.Context, in production.TaskPatch) {
		if t, ok := h.loadTask(c, PermItemUpdateTask); ok {
			t, err := h.Production.Update(c.Request.Context(), t, in)
			httpx.Write(c, http.StatusOK, t, err)
		}
	}))
	h.registerItems(g.Group("/items"))
}
