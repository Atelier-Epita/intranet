package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/history"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
)

func (h *Handler) itemHistory(c *gin.Context) {
	p, before, ok := params(c)
	if !ok {
		return
	}
	it, ok := h.loadItem(c, PermRead)
	if !ok {
		return
	}
	es, err := h.History.Item(c.Request.Context(), it.ID, before, p.Limit+1)
	respond(c, es, err, p.Limit, func(e history.Entry) string { return e.ID })
}

func (h *Handler) listMovements(c *gin.Context) {
	p, before, ok := params(c)
	if !ok {
		return
	}
	it, ok := h.loadItem(c, PermRead)
	if !ok {
		return
	}
	ms, err := h.Items.Movements(c.Request.Context(), it.ID, before, p.Limit+1)
	respond(c, ms, err, p.Limit, func(m item.MovementView) string { return m.ID })
}

type movementResult struct {
	Item     item.Item           `json:"item"`
	Movement item.StockMovedData `json:"movement"`
}

func (h *Handler) addMovement(c *gin.Context) {
	var m item.Movement
	if !httpx.BindJSON(c, &m) {
		return
	}
	ctx := c.Request.Context()
	it, err := h.Items.Load(ctx, c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if !h.check(c, PermStockAdjust, item.StockARN(it.SiteID, it.ID), it.Parents()...) {
		return
	}
	it, mv, err := h.Items.MoveStock(ctx, it.ID, m)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, movementResult{Item: it, Movement: mv})
}

func (h *Handler) labelSVG(c *gin.Context) {
	var query struct {
		Template string `form:"template" binding:"max=32"`
	}
	if !httpx.BindQuery(c, &query) {
		return
	}
	it, ok := h.loadItem(c, PermRead)
	if !ok {
		return
	}
	svg, template, err := h.renderLabel(c.Request.Context(), it, query.Template)
	if err != nil {
		labelFailure(c, err)
		return
	}
	c.Header("Cache-Control", "private, max-age=300")
	c.Header("Content-Disposition", fmt.Sprintf(`inline; filename="%s-%s.svg"`, it.ShortCode, template))
	c.Data(http.StatusOK, "image/svg+xml", svg)
}

type printBody struct {
	Template  string `json:"template" binding:"max=32"`
	Copies    int    `json:"copies" binding:"omitempty,min=1,max=50"`
	PrinterID string `json:"printer_id" binding:"max=64"`
}

// printLabel queues a print job for the devices service (mocked by the event for now).
func (h *Handler) printLabel(c *gin.Context) {
	var b printBody
	if c.Request.ContentLength != 0 && !httpx.BindJSON(c, &b) {
		return
	}
	if b.Copies == 0 {
		b.Copies = 1
	}
	ctx := c.Request.Context()
	it, err := h.Items.Load(ctx, c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	target := item.LabelARN(it.SiteID, it.ID)
	if !h.check(c, PermLabelPrint, target, it.Parents()...) {
		return
	}
	// Validate the same physical layout used by the preview before queuing a print.
	_, template, err := h.renderLabel(ctx, it, b.Template)
	if err != nil {
		labelFailure(c, err)
		return
	}
	data := item.LabelPrintData{ItemID: it.ID, SiteID: it.SiteID, ShortCode: it.ShortCode,
		QRURL: h.Items.QRURL(it.ShortCode), Copies: b.Copies, PrinterID: b.PrinterID, Template: template}
	rec := store.Record(ctx, PermLabelPrint, target.String()).WithRef("item", it.ARN().String()).WithRef("template", template)
	if err := h.Items.Store.Publish(ctx, item.EventLabelPrint, it.ID, it.SiteID, data, rec); err != nil {
		httpx.Fail(c, problem.Unavailable("print queue unavailable").Wrap(err))
		return
	}
	c.JSON(http.StatusAccepted, data)
}
