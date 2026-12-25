package api

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/template"
)

const mimePDF = "application/pdf"

// changesQuotes reports whether a route changes what quotes show, their bank details included: these ask for a
// step-up, the lists and previews do not.
func changesQuotes(c *gin.Context) bool {
	return c.Request.Method != http.MethodGet && !strings.HasSuffix(c.FullPath(), "/preview")
}

func (h *Handler) registerTemplates(g *gin.RouterGroup) {
	g.Use(func(c *gin.Context) {
		ctx := c.Request.Context()
		err := h.authz(ctx).Check(ctx, access.TemplateManage, access.Collection(access.TypeTemplate, arn.Wildcard))
		if err != nil && problem.From(err).Code == "step_up_required" && !changesQuotes(c) {
			err = nil // the caller holds the permission
		}
		if err != nil {
			httpx.Fail(c, err)
			c.Abort()
		}
	})
	g.GET("", func(c *gin.Context) {
		if limit, before, ok := httpx.PageParams(c); ok {
			items, err := h.Templates.List(c.Request.Context(), before, limit+1)
			httpx.WritePage(c, items, err, limit, func(v template.Version) string { return v.ID })
		}
	})
	g.POST("", func(c *gin.Context) {
		if b, ok := uploadedTemplate(c); ok {
			v, err := h.Templates.Publish(c.Request.Context(), b, c.PostForm("change_note"))
			httpx.Write(c, http.StatusCreated, v, err)
		}
	})
	g.POST("/preview", func(c *gin.Context) {
		if b, ok := uploadedTemplate(c); ok {
			out, err := h.Templates.Check(c.Request.Context(), b)
			sendFile(c, out, err, mimePDF, "")
		}
	})
	g.GET("/:id/preview", h.templateFile(h.Templates.Preview, mimePDF, "pdf"))
	g.GET("/:id/archive", h.templateFile(h.Templates.Download, "application/zip", "zip"))
	g.POST("/:id/restore", func(c *gin.Context) {
		v, err := h.Templates.Restore(c.Request.Context(), c.Param("id"))
		httpx.Write(c, http.StatusOK, v, err)
	})
}

// templateFile answers a file made from a version.
func (h *Handler) templateFile(read func(context.Context, string) ([]byte, error), mime, ext string) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		v, err := h.Templates.Get(ctx, c.Param("id"))
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		out, err := read(ctx, v.ID)
		sendFile(c, out, err, mime, "modele-devis-v"+strconv.Itoa(v.Number)+"."+ext)
	}
}

func sendFile(c *gin.Context, data []byte, err error, mime, name string) {
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if name != "" {
		c.Header("Content-Disposition", `inline; filename="`+name+`"`)
	}
	c.Data(http.StatusOK, mime, data)
}

// uploadedTemplate reads the zip of the multipart field "file".
func uploadedTemplate(c *gin.Context) (template.Bundle, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, template.MaxZipBytes+1<<16)
	data, err := formFile(c, "file")
	if err != nil {
		httpx.Fail(c, problem.BadRequest("invalid_file", `a zip archive is expected in the multipart field "file" (max 5 MB)`))
		return nil, false
	}
	b, err := template.ReadZip(data)
	if err != nil {
		httpx.Fail(c, err)
		return nil, false
	}
	return b, true
}

func formFile(c *gin.Context, field string) ([]byte, error) {
	fh, err := c.FormFile(field)
	if err != nil {
		return nil, err
	}
	f, err := fh.Open()
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return io.ReadAll(f)
}
