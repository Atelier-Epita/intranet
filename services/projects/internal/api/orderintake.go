package api

import (
	"bytes"
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/order"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
)

const (
	xlsxType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	// maxUpload and maxSubmission bound the spreadsheet and the public form bodies.
	maxUpload     = 2 << 20
	maxSubmission = 512 << 10
)

func (h *Handler) registerIntake(r gin.IRouter, g *gin.RouterGroup) {
	g.GET("/:id/order/template", h.template)
	g.POST("/:id/order/import", h.importSheet)
	g.GET("/:id/order/link", h.getLink)
	g.POST("/:id/order/link", h.openLink)
	g.DELETE("/:id/order/link", h.closeLink)
	// The token travels in the body: never in a URL (logs) and never through the public cache.
	public := r.Group("/v1/public/orders")
	public.POST("/view", h.publicView)
	public.POST("/submit", h.publicSubmit)
}

func (h *Handler) template(c *gin.Context) {
	p, ok := h.loadFor(c, h.canOrder(PermOrderManage))
	if !ok {
		return
	}
	var buf bytes.Buffer
	if err := h.Orders.Template(c.Request.Context(), p, &buf); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="commande.xlsx"`)
	c.Data(http.StatusOK, xlsxType, buf.Bytes())
}

// importSheet reads the multipart field "file"; ?dry_run=true only reports.
func (h *Handler) importSheet(c *gin.Context) {
	p, ok := h.loadFor(c, h.canOrder(PermOrderManage))
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUpload)
	file, _, err := c.Request.FormFile("file")
	if err != nil {
		httpx.Fail(c, problem.Validation(map[string]string{"file": "required"}))
		return
	}
	defer func() { _ = file.Close() }()
	report, err := h.Orders.Import(c.Request.Context(), p, file, c.Query("dry_run") == "true")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, report)
}

// linkState describes the client link; Token is only returned when the link is created.
type linkState struct {
	Open  bool        `json:"open"`
	Link  *order.Link `json:"link,omitempty"`
	Token string      `json:"token,omitempty"`
}

func (h *Handler) getLink(c *gin.Context) {
	p, ok := h.loadFor(c, h.canOrder(PermOrderManage))
	if !ok {
		return
	}
	l, found, err := h.Orders.Link(c.Request.Context(), p)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	out := linkState{Open: found}
	if found {
		out.Link = &l
	}
	c.JSON(http.StatusOK, out)
}

type linkBody struct {
	Days int `json:"days"`
}

func (h *Handler) openLink(c *gin.Context) {
	mutation(h, h.canOrder(PermOrderManage), http.StatusCreated,
		func(ctx context.Context, p project.Project, _ string, b linkBody) (linkState, error) {
			l, token, err := h.Orders.OpenLink(ctx, p, b.Days)
			return linkState{Open: true, Link: &l, Token: token}, err
		})(c)
}

func (h *Handler) closeLink(c *gin.Context) {
	p, ok := h.loadFor(c, h.canOrder(PermOrderManage))
	if !ok {
		return
	}
	if err := h.Orders.CloseLink(c.Request.Context(), p); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type publicBody struct {
	Token string            `json:"token"`
	Items []order.ItemInput `json:"items"`
}

// linked binds a public body and returns the project its token opens.
func (h *Handler) linked(c *gin.Context) (project.Project, publicBody, bool) {
	var b publicBody
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxSubmission)
	c.Header("Cache-Control", "no-store")
	if !httpx.BindJSON(c, &b) {
		return project.Project{}, b, false
	}
	ctx := c.Request.Context()
	id, err := h.Orders.Resolve(ctx, b.Token)
	var p project.Project
	if err == nil {
		p, err = h.Projects.Load(ctx, id)
	}
	if err == nil {
		err = order.Accepting(p)
	}
	if err != nil {
		httpx.Fail(c, err)
		return p, b, false
	}
	return p, b, true
}

func (h *Handler) publicView(c *gin.Context) {
	p, _, ok := h.linked(c)
	if !ok {
		return
	}
	h.writeClientView(c, p)
}

func (h *Handler) publicSubmit(c *gin.Context) {
	p, b, ok := h.linked(c)
	if !ok {
		return
	}
	if err := h.Orders.Submit(c.Request.Context(), p, b.Items); err != nil {
		httpx.Fail(c, err)
		return
	}
	h.writeClientView(c, p)
}

func (h *Handler) writeClientView(c *gin.Context, p project.Project) {
	view, err := h.Orders.ClientView(c.Request.Context(), p)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}
