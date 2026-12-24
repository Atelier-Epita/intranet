package api

import (
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
)

// orderView is an order with what the caller may do on it now (authz decisions and state,
// computed per request, never stored).
type orderView struct {
	order.Order
	Capabilities map[string]bool `json:"capabilities"`
	// NextStatus is the next step of the workflow, if any.
	NextStatus string `json:"next_status,omitempty"`
}

type orderQuery struct {
	Site     string `form:"site" binding:"max=64"`
	Status   string `form:"status" binding:"max=200"`
	Customer string `form:"customer" binding:"max=26"`
	Query    string `form:"q" binding:"max=200"`
}

func allows(sc authzclient.Scope, o order.Order) bool {
	return sc.All || slices.Contains(sc.Sites, o.SiteID) || slices.Contains(sc.IDs, o.ID)
}

// views decorates orders with the caller's capabilities, from one scope lookup per permission.
func (h *Handler) views(c *gin.Context, orders ...order.Order) ([]orderView, error) {
	ctx := c.Request.Context()
	scopes := map[string]authzclient.Scope{}
	for _, p := range []string{order.PermUpdate, order.PermDelete, order.PermConfirm, order.PermCancel} {
		sc, err := h.Authz.Lookup(ctx, p)
		if err != nil {
			return nil, err
		}
		scopes[p] = sc
	}
	out := make([]orderView, len(orders))
	for i, o := range orders {
		o.Production = o.Mirror()
		next := o.Next()
		can := func(perm string, ok bool) bool { return ok && allows(scopes[perm], o) }
		out[i] = orderView{Order: o, NextStatus: next, Capabilities: map[string]bool{
			"edit":    can(order.PermUpdate, o.Editable()),
			"delete":  can(order.PermDelete, o.Status == order.StatusDraft),
			"confirm": can(order.PermConfirm, o.CanMove(order.StatusConfirmed)),
			"cancel":  can(order.PermCancel, o.CanMove(order.StatusCancelled)),
			"advance": can(order.PermUpdate, next != "" && next != order.StatusConfirmed),
			"quote":   can(order.PermUpdate, o.Editable() && len(o.Lines) > 0),
			"invoice": can(order.PermUpdate, o.Status != order.StatusDraft && o.Editable()),
			"receive": can(order.PermUpdate, o.Editable()),
			"project": can(order.PermUpdate, o.ProjectID == "" && o.CanProduce()),
		}}
	}
	return out, nil
}

func (h *Handler) sendOrder(c *gin.Context, status int, o order.Order, err error) {
	var vs []orderView
	if err == nil {
		vs, err = h.views(c, o)
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(status, vs[0])
}

// loadOrder loads the order of the path and checks perm on it.
func (h *Handler) loadOrder(c *gin.Context, perm string) (order.Order, bool) {
	o, err := h.Orders.Load(c.Request.Context(), c.Param("id"))
	return loaded(h, c, perm, o, err)
}

func (h *Handler) listOrders(c *gin.Context) {
	limit, after, sorted, ok := httpx.SortParams(c, order.Sorts)
	var q orderQuery
	if !ok || !httpx.BindQuery(c, &q) {
		return
	}
	scope, err := h.Authz.Lookup(c.Request.Context(), order.PermRead)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	f := order.Filter{Order: sorted, Scope: scope, Site: q.Site, Customer: q.Customer, Query: q.Query}
	if q.Status != "" {
		f.Statuses = strings.Split(q.Status, ",")
	}
	var vs []orderView
	list, err := h.Orders.List(c.Request.Context(), f, after, limit+1)
	if err == nil {
		vs, err = h.views(c, list...)
	}
	httpx.WriteSorted(c, vs, err, limit, sorted, func(v orderView) string { return v.ID })
}

func (h *Handler) registerOrders(g *gin.RouterGroup) {
	g.GET("", h.listOrders)
	g.POST("", bind(func(c *gin.Context, in order.Input) {
		o, err := h.Orders.Prepare(c.Request.Context(), in)
		if o, ok := loaded(h, c, order.PermCreate, o, err); ok {
			o, err := h.Orders.Create(c.Request.Context(), o)
			h.sendOrder(c, http.StatusCreated, o, err)
		}
	}))
	g.GET("/:id", func(c *gin.Context) {
		if o, ok := h.loadOrder(c, order.PermRead); ok {
			h.sendOrder(c, http.StatusOK, o, nil)
		}
	})
	g.PUT("/:id", bind(func(c *gin.Context, in order.Input) {
		if o, ok := h.loadOrder(c, order.PermUpdate); ok {
			o, err := h.Orders.Update(c.Request.Context(), o, in)
			if err == nil {
				h.syncStock(c, o)
			}
			h.sendOrder(c, http.StatusOK, o, err)
		}
	}))
	g.DELETE("/:id", func(c *gin.Context) {
		if o, ok := h.loadOrder(c, order.PermDelete); ok {
			httpx.NoContent(c, h.Orders.Delete(c.Request.Context(), o))
		}
	})
	h.registerOrderActions(g)
}
