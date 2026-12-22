package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/label"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/location"
)

func (h *Handler) labelTemplates(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	if _, ok := h.scope(c, PermRead); !ok {
		return
	}
	formats := label.Templates()
	if after != "" {
		index := slices.IndexFunc(formats, func(t label.Template) bool { return t.ID == after })
		if index < 0 {
			httpx.Fail(c, problem.BadRequest("invalid_cursor", "unknown label template cursor"))
			return
		}
		formats = formats[index+1:]
	}
	httpx.WritePage(c, formats, nil, limit, func(t label.Template) string { return t.ID })
}

func (h *Handler) renderLabel(ctx context.Context, it item.Item, id string) ([]byte, string, error) {
	template, err := label.Resolve(id)
	if err != nil {
		return nil, "", err
	}
	content := label.Content{Template: template.ID, Code: it.ShortCode, Name: it.Name, Site: it.SiteID,
		URL: h.Items.QRURL(it.ShortCode), Brand: it.Brand, Model: it.Model, Category: it.Category, Serial: it.Serial}
	if it.LocationID != "" && (template.ID == "medium" || template.ID == "large") {
		loc, err := h.Locations.Get(ctx, it.LocationID)
		if err != nil && problem.From(err).Status != http.StatusNotFound {
			return nil, template.ID, err
		}
		if err == nil {
			content.Location = loc.Name
		}
	}
	svg, err := label.SVG(content)
	return svg, template.ID, err
}

// renderLocationLabel renders the sticker of a location: its name, type and parent.
func (h *Handler) renderLocationLabel(ctx context.Context, l location.Location, id string) ([]byte, string, error) {
	template, err := label.Resolve(id)
	if err != nil {
		return nil, "", err
	}
	v, err := h.Locations.View(ctx, l)
	if err != nil {
		return nil, template.ID, err
	}
	content := label.Content{Template: template.ID, Code: l.ShortCode, Name: l.Name, Site: l.SiteID, URL: h.Items.QRURL(l.ShortCode)}
	if n := len(v.Ancestors); n > 0 {
		content.Location = v.Ancestors[n-1].Name
	}
	svg, err := label.SVG(content)
	return svg, template.ID, err
}

func labelFailure(c *gin.Context, err error) {
	switch {
	case errors.Is(err, label.ErrTemplate):
		httpx.Fail(c, problem.Validation(map[string]string{"template": "oneof"}))
	case errors.Is(err, label.ErrQRTooDense):
		httpx.Fail(c, problem.Validation(map[string]string{"template": "qr_too_dense"}).WithCode("label_too_small"))
	default:
		httpx.Fail(c, err)
	}
}

type labelQuery struct {
	Template string `form:"template" binding:"max=32"`
}

func (h *Handler) labelSVG(c *gin.Context) {
	var q labelQuery
	if !httpx.BindQuery(c, &q) {
		return
	}
	if it, ok := h.loadItem(c, PermRead); ok {
		svg, template, err := h.renderLabel(c.Request.Context(), it, q.Template)
		writeLabel(c, it.ShortCode, svg, template, err)
	}
}

func (h *Handler) locationLabelSVG(c *gin.Context) {
	var q labelQuery
	if !httpx.BindQuery(c, &q) {
		return
	}
	if l, ok := h.loadLocation(c, PermLocationRead); ok {
		svg, template, err := h.renderLocationLabel(c.Request.Context(), l, q.Template)
		writeLabel(c, l.ShortCode, svg, template, err)
	}
}

func writeLabel(c *gin.Context, code string, svg []byte, template string, err error) {
	if err != nil {
		labelFailure(c, err)
		return
	}
	c.Header("Cache-Control", "private, max-age=300")
	c.Header("Content-Disposition", fmt.Sprintf(`inline; filename="%s-%s.svg"`, code, template))
	c.Data(http.StatusOK, "image/svg+xml", svg)
}

type printBody struct {
	Template  string `json:"template" binding:"max=32"`
	Copies    int    `json:"copies" binding:"omitempty,min=1,max=50"`
	PrinterID string `json:"printer_id" binding:"max=64"`
}

func bindPrint(c *gin.Context) (printBody, bool) {
	var b printBody
	if c.Request.ContentLength != 0 && !httpx.BindJSON(c, &b) {
		return b, false
	}
	b.Copies = max(b.Copies, 1)
	return b, true
}

// printLabel queues the print job of an item label for the devices service.
func (h *Handler) printLabel(c *gin.Context) {
	b, ok := bindPrint(c)
	if !ok {
		return
	}
	it, ok := h.loadItemAs(c, PermLabelPrint, item.LabelARN)
	if !ok {
		return
	}
	// Validate the same physical layout used by the preview before queuing a print.
	_, template, err := h.renderLabel(c.Request.Context(), it, b.Template)
	h.queueLabel(c, item.LabelPrintData{ItemID: it.ID, SiteID: it.SiteID, ShortCode: it.ShortCode, Copies: b.Copies,
		PrinterID: b.PrinterID, Template: template}, "item", it.ARN(), err)
}

// printLocationLabel queues the print job of a location label for the devices service.
func (h *Handler) printLocationLabel(c *gin.Context) {
	b, ok := bindPrint(c)
	if !ok {
		return
	}
	l, err := h.Locations.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if !h.check(c, PermLabelPrint, item.LabelARN(l.SiteID, l.ID), arn.Site(l.SiteID)) {
		return
	}
	_, template, err := h.renderLocationLabel(c.Request.Context(), l, b.Template)
	h.queueLabel(c, item.LabelPrintData{ItemID: l.ID, SiteID: l.SiteID, ShortCode: l.ShortCode, Copies: b.Copies,
		PrinterID: b.PrinterID, Template: template, Source: item.SourceLocation}, "location", location.ARN(l.SiteID, l.ID), err)
}

// queueLabel publishes and audits a print request; err is the result of rendering the label.
func (h *Handler) queueLabel(c *gin.Context, data item.LabelPrintData, kind string, target arn.ARN, err error) {
	if err != nil {
		labelFailure(c, err)
		return
	}
	data.QRURL = h.Items.QRURL(data.ShortCode)
	ctx := c.Request.Context()
	rec := h.Items.Store.Record(ctx, PermLabelPrint, item.LabelARN(data.SiteID, data.ItemID).String()).
		WithRef(kind, target.String()).WithRef("template", data.Template)
	if err := h.Items.Store.Emit(ctx, docstore.Effects{Audit: []audit.Record{rec}, Events: []docstore.Event{
		{Type: item.EventLabelPrint, Subject: data.ItemID, Site: data.SiteID, Data: data}}}); err != nil {
		httpx.Fail(c, problem.Unavailable("print queue unavailable").Wrap(err))
		return
	}
	c.JSON(http.StatusAccepted, data)
}
