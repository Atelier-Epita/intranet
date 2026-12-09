package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
)

// PermStockReserve lets a caller hold, release and consume stock for a use (a sales order).
const PermStockReserve = "inventory.stock.reserve"

type reservationResult struct {
	Item item.Item `json:"item"`
	item.Held
}

// reservable loads the item of the path and checks the reservation permission on its stock.
func (h *Handler) reservable(c *gin.Context) (item.Item, bool) {
	it, err := h.Items.Load(c.Request.Context(), c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return it, false
	}
	return it, h.check(c, PermStockReserve, item.StockARN(it.SiteID, it.ID), it.Parents()...)
}

func (h *Handler) registerReservations(g *gin.RouterGroup) {
	g.GET("/items/:id/reservations", func(c *gin.Context) {
		if it, ok := h.loadItem(c, PermRead); ok {
			rs := it.Reservations
			if rs == nil {
				rs = []item.Reservation{}
			}
			c.JSON(http.StatusOK, gin.H{"items": rs, "quantity": it.Quantity, "reserved": it.Reserved, "available": it.Available()})
		}
	})
	g.POST("/items/:id/reservations", func(c *gin.Context) {
		var in item.ReserveInput
		if !httpx.BindJSON(c, &in) {
			return
		}
		if it, ok := h.reservable(c); ok {
			it, held, err := h.Items.Reserve(c.Request.Context(), it.ID, in)
			if err != nil {
				httpx.Fail(c, err)
				return
			}
			c.JSON(http.StatusOK, reservationResult{Item: it, Held: held})
		}
	})
	g.POST("/items/:id/reservations/release", func(c *gin.Context) {
		var in item.KeyInput
		if !httpx.BindJSON(c, &in) {
			return
		}
		if it, ok := h.reservable(c); ok {
			it, err := h.Items.Release(c.Request.Context(), it.ID, in)
			if err != nil {
				httpx.Fail(c, err)
				return
			}
			c.JSON(http.StatusOK, it)
		}
	})
	g.POST("/items/:id/reservations/consume", func(c *gin.Context) {
		var in item.KeyInput
		if !httpx.BindJSON(c, &in) {
			return
		}
		if it, ok := h.reservable(c); ok {
			it, mv, err := h.Items.Consume(c.Request.Context(), it.ID, in)
			if err != nil {
				httpx.Fail(c, err)
				return
			}
			c.JSON(http.StatusOK, movementResult{Item: it, Movement: mv})
		}
	})
}
