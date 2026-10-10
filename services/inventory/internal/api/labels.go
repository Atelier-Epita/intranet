package api

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/label"
)

func (h *Handler) labelTemplates(c *gin.Context) {
	p, after, ok := params(c)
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
	c.JSON(http.StatusOK, pagination.NewPage(formats, p.Limit, func(t label.Template) pagination.Cursor { return pagination.Cursor{ID: t.ID} }))
}

func (h *Handler) renderLabel(ctx context.Context, it item.Item, id string) ([]byte, string, error) {
	template, err := label.Resolve(id)
	if err != nil {
		return nil, "", err
	}
	content := label.Content{Template: template.ID, Code: it.ShortCode, Name: it.Name, Site: it.SiteID,
		URL: h.Items.QRURL(it.ShortCode), Brand: it.Brand, Model: it.Model, Category: it.Category, Serial: it.Serial}
	if it.LocationID != "" && (template.ID == "medium" || template.ID == "large") {
		location, err := h.Locations.Get(ctx, it.LocationID)
		if err != nil && problem.From(err).Status != http.StatusNotFound {
			return nil, template.ID, err
		}
		if err == nil {
			content.Location = location.Name
		}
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
