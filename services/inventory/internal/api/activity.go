package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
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

// printLabel queues a print job for the devices service.
func (h *Handler) printLabel(c *gin.Context) {
	var b printBody
	if c.Request.ContentLength != 0 && !httpx.BindJSON(c, &b) {
		return
	}
	if b.Copies == 0 {
		b.Copies = 1
	}
	it, ok := h.loadItemAs(c, PermLabelPrint, item.LabelARN)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	// Validate the same physical layout used by the preview before queuing a print.
	_, template, err := h.renderLabel(ctx, it, b.Template)
	if err != nil {
		labelFailure(c, err)
		return
	}
	data := item.LabelPrintData{ItemID: it.ID, SiteID: it.SiteID, ShortCode: it.ShortCode,
		QRURL: h.Items.QRURL(it.ShortCode), Copies: b.Copies, PrinterID: b.PrinterID, Template: template}
	rec := h.Items.Store.Record(ctx, PermLabelPrint, item.LabelARN(it.SiteID, it.ID).String()).
		WithRef("item", it.ARN().String()).WithRef("template", template)
	if err := h.Items.Store.Emit(ctx, docstore.Effects{Audit: []audit.Record{rec}, Events: []docstore.Event{
		{Type: item.EventLabelPrint, Subject: it.ID, Site: it.SiteID, Data: data}}}); err != nil {
		httpx.Fail(c, problem.Unavailable("print queue unavailable").Wrap(err))
		return
	}
	c.JSON(http.StatusAccepted, data)
}
