package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/history"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
)

func (h *Handler) itemHistory(c *gin.Context) {
	limit, before, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	if it, v, ok := h.readItem(c); ok {
		es, err := h.History.Item(c.Request.Context(), it.ID, before, limit+1)
		for _, e := range es {
			v.entry(it, e)
		}
		httpx.WritePage(c, es, err, limit, func(e history.Entry) string { return e.ID })
	}
}

func (h *Handler) listMovements(c *gin.Context) {
	limit, before, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	if it, v, ok := h.readItem(c); ok {
		ms, err := h.Items.Movements(c.Request.Context(), it.ID, before, limit+1)
		for i := range ms {
			ms[i].StockMovedData = v.movement(it, ms[i].StockMovedData)
		}
		httpx.WritePage(c, ms, err, limit, func(m item.MovementView) string { return m.ID })
	}
}

func (h *Handler) addMovement(c *gin.Context) {
	var m item.Movement
	if !httpx.BindJSON(c, &m) {
		return
	}
	it, ok := h.loadItemAs(c, PermStockAdjust, item.StockARN)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	if err := h.checkProject(ctx, PermStockAdjust, item.StockARN(it.SiteID, it.ID), it, m.ProjectID); err != nil {
		httpx.Fail(c, err)
		return
	}
	h.replyMoved(c, http.StatusCreated)(h.Items.MoveStock(ctx, it.ID, m))
}
