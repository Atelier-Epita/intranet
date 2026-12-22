package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
)

func (h *Handler) registerReservations(g *gin.RouterGroup) {
	g.GET("/items/:id/reservations", func(c *gin.Context) {
		if it, ok := h.loadItem(c, PermRead); ok {
			c.JSON(http.StatusOK, gin.H{"items": append([]item.Reservation{}, it.Reservations...), "quantity": it.Quantity,
				"reserved": it.Reserved, "available": it.Available()})
		}
	})
	g.POST("/items/:id/reservations", func(c *gin.Context) {
		var in item.ReserveInput
		if h.canReserve(c, &in) {
			reply[item.Reserved](c, http.StatusOK)(h.Items.Reserve(c.Request.Context(), c.Param("id"), in))
		}
	})
	g.POST("/items/:id/reservations/release", func(c *gin.Context) {
		var in item.KeyInput
		if h.canReserve(c, &in) {
			reply[item.Item](c, http.StatusOK)(h.Items.Release(c.Request.Context(), c.Param("id"), in))
		}
	})
	g.POST("/items/:id/reservations/consume", func(c *gin.Context) {
		var in item.KeyInput
		if h.canReserve(c, &in) {
			reply[item.Moved](c, http.StatusOK)(h.Items.Consume(c.Request.Context(), c.Param("id"), in))
		}
	})
}

// canReserve binds the body to in and checks the reservation permission on the stock of the item.
func (h *Handler) canReserve(c *gin.Context, in any) bool {
	if !httpx.BindJSON(c, in) {
		return false
	}
	_, ok := h.loadItemAs(c, PermStockReserve, item.StockARN)
	return ok
}
