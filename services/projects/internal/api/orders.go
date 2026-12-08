package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/order"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
)

// maxRunning bounds the orders in production considered by the to-do list.
const maxRunning = 200

func (h *Handler) registerOrders(g *gin.RouterGroup) {
	g.GET("/orders", h.orders)
	g.GET("/orders/todo", h.todo)
	g.GET("/:id/order", h.orderSummary)
	g.POST("/:id/order/articles", h.createArticle)
	g.PUT("/:id/order/articles/:sub", h.updateArticle)
	g.DELETE("/:id/order/articles/:sub", h.deleteOrderSub(h.Orders.DeleteArticle))
	g.GET("/:id/order/items", h.listItems)
	g.POST("/:id/order/items", h.createItems)
	g.PUT("/:id/order/items/:sub", h.updateItem)
	g.DELETE("/:id/order/items/:sub", h.deleteOrderSub(h.Orders.DeleteItem))
	g.POST("/:id/order/items/:sub/handover", h.handover)
	g.GET("/:id/order/tasks", h.listTasks)
	g.POST("/:id/order/tasks/actions", h.actOnTasks)
	g.PUT("/:id/order/tasks/:sub/file", h.setTaskFile)
}

// canOrder allows project members, the owner and holders of perm.
func (h *Handler) canOrder(perm string) checkFn {
	return func(ctx context.Context, p project.Project) error {
		if p.IsMember(uid(ctx)) {
			return nil
		}
		return h.authorize(ctx, perm, p)
	}
}

// visibleOrders returns the orders on which the caller holds perm, in the given status.
func (h *Handler) visibleOrders(ctx context.Context, perm, status, after string, limit int) ([]project.Project, error) {
	ids, err := h.Orders.OrderIDs(ctx)
	if err != nil {
		return nil, err
	}
	scope, err := h.Authz.Lookup(ctx, perm)
	if err != nil {
		return nil, err
	}
	f := project.Filter{Scope: scope, UserID: uid(ctx), Status: status, Only: append([]string{}, ids...)}
	return h.Projects.List(ctx, f, after, limit)
}

func (h *Handler) orders(c *gin.Context) {
	p, after, ok := params(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	status := c.Query("status")
	if status != "" && !project.ValidStatus(status) {
		httpx.Fail(c, problem.Validation(map[string]string{"status": "invalid"}))
		return
	}
	projects, err := h.visibleOrders(ctx, PermOrderRead, status, after, p.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	rows, err := h.Orders.Overview(ctx, projects, uid(ctx))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	page(c, rows, p.Limit, func(r order.OrderRow) string { return r.ProjectID })
}

func (h *Handler) todo(c *gin.Context) {
	p, after, ok := params(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	running, err := h.visibleOrders(ctx, PermOrderProduce, project.StatusOngoing, "", maxRunning)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	byID := map[string]project.Project{}
	for _, v := range running {
		byID[v.ID] = v
	}
	groups, err := h.Orders.Todo(ctx, byID, uid(ctx), after, p.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	page(c, groups, p.Limit, func(g order.TodoGroup) string { return g.OperationID })
}

// orderCapabilities tells what the caller may do on an order.
type orderCapabilities struct {
	Manage  bool `json:"manage"`
	Produce bool `json:"produce"`
}

func (h *Handler) orderSummary(c *gin.Context) {
	p, ok := h.loadFor(c, h.canOrder(PermOrderRead))
	if !ok {
		return
	}
	ctx := c.Request.Context()
	s, err := h.Orders.Summary(ctx, p, uid(ctx))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, struct {
		order.Summary
		Name         string            `json:"name"`
		Status       string            `json:"status"`
		Capabilities orderCapabilities `json:"capabilities"`
	}{s, p.Name, p.Status, orderCapabilities{
		Manage:  h.canOrder(PermOrderManage)(ctx, p) == nil,
		Produce: h.canOrder(PermOrderProduce)(ctx, p) == nil,
	}})
}

func (h *Handler) createArticle(c *gin.Context) {
	mutation(h, h.canOrder(PermOrderManage), http.StatusCreated,
		func(ctx context.Context, p project.Project, _ string, b order.ArticleInput) (order.Article, error) {
			return h.Orders.CreateArticle(ctx, p, b)
		})(c)
}

func (h *Handler) updateArticle(c *gin.Context) {
	mutation(h, h.canOrder(PermOrderManage), http.StatusOK, h.Orders.UpdateArticle)(c)
}

func (h *Handler) deleteOrderSub(remove func(context.Context, project.Project, string) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		p, ok := h.loadFor(c, h.canOrder(PermOrderManage))
		if !ok {
			return
		}
		if err := remove(c.Request.Context(), p, c.Param("sub")); err != nil {
			httpx.Fail(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func (h *Handler) listItems(c *gin.Context) {
	pg, after, ok := params(c)
	if !ok {
		return
	}
	p, ok := h.loadFor(c, h.canOrder(PermOrderRead))
	if !ok {
		return
	}
	f := order.ItemFilter{ArticleID: c.Query("article"), Status: c.Query("status"), Query: c.Query("q")}
	items, err := h.Orders.Items(c.Request.Context(), p, f, after, pg.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	page(c, items, pg.Limit, func(v order.Item) string { return v.ID })
}

type itemBatch struct {
	Items []order.ItemInput `json:"items"`
}

func (h *Handler) createItems(c *gin.Context) {
	mutation(h, h.canOrder(PermOrderManage), http.StatusCreated,
		func(ctx context.Context, p project.Project, _ string, b itemBatch) (pagination.Page[order.Item], error) {
			items, err := h.Orders.CreateItems(ctx, p, b.Items)
			return pagination.Page[order.Item]{Items: items}, err
		})(c)
}

func (h *Handler) updateItem(c *gin.Context) {
	mutation(h, h.canOrder(PermOrderManage), http.StatusOK, h.Orders.UpdateItem)(c)
}

type handoverBody struct {
	Given bool `json:"given"`
}

func (h *Handler) handover(c *gin.Context) {
	mutation(h, h.canOrder(PermOrderProduce), http.StatusOK,
		func(ctx context.Context, p project.Project, sub string, b handoverBody) (order.Item, error) {
			return h.Orders.Handover(ctx, p, sub, b.Given)
		})(c)
}

func (h *Handler) listTasks(c *gin.Context) {
	pg, after, ok := params(c)
	if !ok {
		return
	}
	p, ok := h.loadFor(c, h.canOrder(PermOrderRead))
	if !ok {
		return
	}
	ctx := c.Request.Context()
	f := order.TaskFilter{OperationID: c.Query("operation"), Status: c.Query("status"), Open: c.Query("open") == "true"}
	if c.Query("mine") == "true" {
		f.AssigneeID = uid(ctx)
	}
	tasks, err := h.Orders.Tasks(ctx, p, f, after, pg.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	page(c, tasks, pg.Limit, func(v order.Task) string { return v.ID })
}

func (h *Handler) actOnTasks(c *gin.Context) {
	mutation(h, h.canOrder(PermOrderProduce), http.StatusOK,
		func(ctx context.Context, p project.Project, _ string, b order.Action) (pagination.Page[order.Task], error) {
			who := order.Actor{UserID: uid(ctx), Manager: h.canOrder(PermOrderManage)(ctx, p) == nil}
			if who.UserID == "" {
				return pagination.Page[order.Task]{}, problem.Forbidden("a user account is required")
			}
			tasks, err := h.Orders.Act(ctx, p, b, who)
			return pagination.Page[order.Task]{Items: tasks}, err
		})(c)
}

type taskFileBody struct {
	// FileID is empty to detach the file.
	FileID string `json:"file_id"`
}

func (h *Handler) setTaskFile(c *gin.Context) {
	mutation(h, h.canOrder(PermOrderProduce), http.StatusOK,
		func(ctx context.Context, p project.Project, sub string, b taskFileBody) (order.Task, error) {
			return h.Orders.SetTaskFile(ctx, p, sub, b.FileID)
		})(c)
}
