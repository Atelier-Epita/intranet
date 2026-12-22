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
	if it, ok := h.loadItem(c, PermRead); ok {
		es, err := h.History.Item(c.Request.Context(), it.ID, before, limit+1)
		httpx.WritePage(c, es, err, limit, func(e history.Entry) string { return e.ID })
	}
}

func (h *Handler) listMovements(c *gin.Context) {
	limit, before, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	if it, ok := h.loadItem(c, PermRead); ok {
		ms, err := h.Items.Movements(c.Request.Context(), it.ID, before, limit+1)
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
	reply[item.Moved](c, http.StatusCreated)(h.Items.MoveStock(ctx, it.ID, m))
}
