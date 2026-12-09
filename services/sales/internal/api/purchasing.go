package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/purchasing"
)

// loadLink loads the link of the path and checks that it belongs to the order of the path.
func (h *Handler) loadLink(c *gin.Context, o order.Order) (purchasing.Link, bool) {
	l, err := h.Purchasing.Link(c.Request.Context(), c.Param("link"))
	if err == nil && l.OrderID != o.ID {
		err = problem.NotFound("link_not_found", "purchase link not found")
	}
	if err != nil {
		httpx.Fail(c, err)
		return l, false
	}
	return l, true
}

// registerPurchasing mounts the purchase links, the trace and the margin of orders. Reading them
// needs the dashboard permission (they show costs), changing links the order update permission.
func (h *Handler) registerPurchasing(g *gin.RouterGroup) {
	g.GET("/orders/:id/purchases", func(c *gin.Context) {
		if o, ok := h.loadOrder(c, PermDashboardRead); ok {
			ls, err := h.Purchasing.Links(c.Request.Context(), o.ID)
			respond(c, http.StatusOK, gin.H{"items": ls}, err)
		}
	})
	g.POST("/orders/:id/purchases", func(c *gin.Context) {
		var in purchasing.LinkInput
		if !httpx.BindJSON(c, &in) {
			return
		}
		if o, ok := h.loadOrder(c, order.PermUpdate); ok {
			l, err := h.Purchasing.Add(c.Request.Context(), o, in)
			respond(c, http.StatusCreated, l, err)
		}
	})
	g.POST("/orders/:id/purchases/:link/refresh", func(c *gin.Context) {
		if o, ok := h.loadOrder(c, order.PermUpdate); ok {
			if l, ok := h.loadLink(c, o); ok {
				l, err := h.Purchasing.Refresh(c.Request.Context(), l)
				respond(c, http.StatusOK, l, err)
			}
		}
	})
	g.DELETE("/orders/:id/purchases/:link", func(c *gin.Context) {
		if o, ok := h.loadOrder(c, order.PermUpdate); ok {
			if l, ok := h.loadLink(c, o); ok {
				done(c, h.Purchasing.Remove(c.Request.Context(), l))
			}
		}
	})
	g.GET("/orders/:id/trace", func(c *gin.Context) {
		if o, ok := h.loadOrder(c, PermDashboardRead); ok {
			t, err := h.Purchasing.Trace(c.Request.Context(), o)
			respond(c, http.StatusOK, t, err)
		}
	})
	g.GET("/orders/:id/margin", func(c *gin.Context) {
		if o, ok := h.loadOrder(c, PermDashboardRead); ok {
			m, err := h.Purchasing.Margin(c.Request.Context(), o)
			respond(c, http.StatusOK, m, err)
		}
	})
}
