package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/purchasing"
)

// registerPurchasing mounts the purchase links, the trace and the margin of orders. Reading them
// needs the dashboard permission (they show costs), changing links the order update permission.
func (h *Handler) registerPurchasing(g *gin.RouterGroup) {
	g = g.Group("/orders/:id")
	// link loads the link of the path, which must belong to the order of the path.
	link := func(c *gin.Context) (purchasing.Link, bool) {
		o, ok := h.loadOrder(c, order.PermUpdate)
		if !ok {
			return purchasing.Link{}, false
		}
		l, err := h.Purchasing.Link(c.Request.Context(), o.ID, c.Param("link"))
		return found(c, l, err)
	}
	g.GET("/purchases", func(c *gin.Context) {
		if o, ok := h.loadOrder(c, PermDashboardRead); ok {
			ls, err := h.Purchasing.Links(c.Request.Context(), o.ID)
			httpx.Write(c, http.StatusOK, listOf(ls), err)
		}
	})
	g.POST("/purchases", bind(func(c *gin.Context, in purchasing.LinkInput) {
		if o, ok := h.loadOrder(c, order.PermUpdate); ok {
			l, err := h.Purchasing.Add(c.Request.Context(), o, in)
			httpx.Write(c, http.StatusCreated, l, err)
		}
	}))
	g.POST("/purchases/:link/refresh", func(c *gin.Context) {
		if l, ok := link(c); ok {
			l, err := h.Purchasing.Refresh(c.Request.Context(), l)
			httpx.Write(c, http.StatusOK, l, err)
		}
	})
	g.DELETE("/purchases/:link", func(c *gin.Context) {
		if l, ok := link(c); ok {
			httpx.NoContent(c, h.Purchasing.Remove(c.Request.Context(), l))
		}
	})
	g.GET("/trace", func(c *gin.Context) {
		if o, ok := h.loadOrder(c, PermDashboardRead); ok {
			t, err := h.Purchasing.Trace(c.Request.Context(), o)
			httpx.Write(c, http.StatusOK, t, err)
		}
	})
	g.GET("/margin", func(c *gin.Context) {
		if o, ok := h.loadOrder(c, PermDashboardRead); ok {
			m, err := h.Purchasing.Margin(c.Request.Context(), o)
			httpx.Write(c, http.StatusOK, m, err)
		}
	})
}
