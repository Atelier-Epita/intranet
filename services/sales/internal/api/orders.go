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
		next := ""
		for _, s := range order.Statuses {
			if s != order.StatusCancelled && o.CanMove(s) {
				next = s
			}
		}
		can := func(perm string, ok bool) bool { return ok && allows(scopes[perm], o) }
		invoiceable := o.Status != order.StatusDraft && o.Editable()
		out[i] = orderView{Order: o, NextStatus: next, Capabilities: map[string]bool{
			"edit":    can(order.PermUpdate, o.Editable()),
			"delete":  can(order.PermDelete, o.Status == order.StatusDraft),
			"confirm": can(order.PermConfirm, o.CanMove(order.StatusConfirmed)),
			"cancel":  can(order.PermCancel, o.CanMove(order.StatusCancelled)),
			"advance": can(order.PermUpdate, next != "" && next != order.StatusConfirmed),
			"quote":   can(order.PermUpdate, o.Editable() && len(o.Lines) > 0),
			"invoice": can(order.PermUpdate, invoiceable),
			"receive": can(order.PermUpdate, o.Editable()),
			"project": can(order.PermUpdate, o.ProjectID == "" && o.CanProduce()),
			"sync":    can(order.PermUpdate, o.ProjectID != "" && o.Editable()),
		}}
	}
	return out, nil
}

func (h *Handler) sendOrder(c *gin.Context, status int, o order.Order, err error) {
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	vs, err := h.views(c, o)
	respond(c, status, firstView(vs), err)
}

func firstView(vs []orderView) any {
	if len(vs) == 0 {
		return nil
	}
	return vs[0]
}

// loadOrder loads the order of the path and checks perm on it.
func (h *Handler) loadOrder(c *gin.Context, perm string) (order.Order, bool) {
	o, err := h.Orders.Load(c.Request.Context(), c.Param("id"))
	if err == nil {
		err = h.Authz.Check(c.Request.Context(), perm, o.ARN(), o.Parents()...)
	}
	if err != nil {
		httpx.Fail(c, err)
		return o, false
	}
	return o, true
}

func (h *Handler) listOrders(c *gin.Context) {
	pg, after, ok := params(c)
	var q orderQuery
	if !ok || !httpx.BindQuery(c, &q) {
		return
	}
	ctx := c.Request.Context()
	scope, err := h.Authz.Lookup(ctx, order.PermRead)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	f := order.Filter{Scope: scope, Site: q.Site, Customer: q.Customer, Query: q.Query}
	if q.Status != "" {
		f.Statuses = strings.Split(q.Status, ",")
	}
	items, err := h.Orders.List(ctx, f, after, pg.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	hasMore := len(items) > pg.Limit
	vs, err := h.views(c, items[:min(len(items), pg.Limit)]...)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if hasMore {
		vs = append(vs, orderView{Order: items[pg.Limit]})
	}
	page(c, vs, pg.Limit, func(v orderView) string { return v.ID })
}

func (h *Handler) registerOrders(g *gin.RouterGroup) {
	g.GET("", h.listOrders)
	g.POST("", func(c *gin.Context) {
		var in order.Input
		if !httpx.BindJSON(c, &in) {
			return
		}
		ctx := c.Request.Context()
		o, err := h.Orders.Prepare(ctx, in)
		if err == nil {
			err = h.Authz.Check(ctx, order.PermCreate, o.ARN(), o.Parents()...)
		}
		if err == nil {
			o, err = h.Orders.Create(ctx, o)
		}
		h.sendOrder(c, http.StatusCreated, o, err)
	})
	g.GET("/:id", func(c *gin.Context) {
		if o, ok := h.loadOrder(c, order.PermRead); ok {
			h.sendOrder(c, http.StatusOK, o, nil)
		}
	})
	g.PUT("/:id", func(c *gin.Context) {
		var in order.Input
		if !httpx.BindJSON(c, &in) {
			return
		}
		if o, ok := h.loadOrder(c, order.PermUpdate); ok {
			o, err := h.Orders.Update(c.Request.Context(), o, in)
			if err == nil {
				h.syncStock(c, o)
			}
			h.sendOrder(c, http.StatusOK, o, err)
		}
	})
	g.DELETE("/:id", func(c *gin.Context) {
		if o, ok := h.loadOrder(c, order.PermDelete); ok {
			done(c, h.Orders.Delete(c.Request.Context(), o))
		}
	})
	h.registerOrderActions(g)
}
