package api

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/stock"
)

type stockView struct {
	Items   []stock.Reservation `json:"items"`
	Summary stock.Summary       `json:"summary"`
}

func sendStock(c *gin.Context, rs []stock.Reservation, err error) {
	httpx.Write(c, http.StatusOK, stockView{Items: rs, Summary: stock.Summarize(rs)}, err)
}

// syncStock reconciles the stock reservations of o after a change. Inventory failures are kept in
// the reservation records and shown on the order; the change that triggered the sync stands.
func (h *Handler) syncStock(c *gin.Context, o order.Order) {
	if _, err := h.Stock.Sync(c.Request.Context(), o); err != nil {
		slog.WarnContext(c.Request.Context(), "stock sync failed", "order", o.ID, "error", err)
	}
}

// registerStock mounts the stock reservations of an order: reading follows the order read
// permission, a manual sync (retrying what inventory refused) the order update permission.
func (h *Handler) registerStock(g *gin.RouterGroup) {
	g.GET("/orders/:id/stock", func(c *gin.Context) {
		if o, ok := h.loadOrder(c, order.PermRead); ok {
			rs, err := h.Stock.List(c.Request.Context(), o.ID)
			sendStock(c, rs, err)
		}
	})
	g.POST("/orders/:id/stock/sync", func(c *gin.Context) {
		if o, ok := h.loadOrder(c, order.PermUpdate); ok {
			rs, err := h.Stock.Sync(c.Request.Context(), o)
			sendStock(c, rs, err)
		}
	})
}
