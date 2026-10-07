// Package api exposes the files REST API.
package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/files/internal/file"
)

// Files is the files service used by the handlers.
type Files interface {
	Upload(ctx context.Context, in file.Upload) (file.File, error)
	Get(ctx context.Context, id string) (file.File, error)
	List(ctx context.Context, owner string, parents []string, p pagination.Params) (pagination.Page[file.File], error)
	URL(ctx context.Context, id, variant string) (file.Link, error)
	Delete(ctx context.Context, id string) error
}

// Handler serves the API.
type Handler struct {
	Files Files
	// MaxBytes bounds an uploaded file.
	MaxBytes int64
}

// Register mounts routes under /v1/files.
func (h *Handler) Register(r gin.IRouter) {
	g := r.Group("/v1/files", principal.RequireAuth())
	g.POST("", h.upload)
	g.GET("", h.list)
	g.GET("/:id", h.get)
	g.GET("/:id/url", h.url)
	g.DELETE("/:id", h.delete)
}

type listQuery struct {
	Owner   string   `form:"owner" binding:"required,max=512"`
	Parents []string `form:"parents" binding:"max=4,dive,max=512"`
	Limit   string   `form:"limit"`
	Cursor  string   `form:"cursor"`
}

func (h *Handler) list(c *gin.Context) {
	var q listQuery
	if !httpx.BindQuery(c, &q) {
		return
	}
	p, err := pagination.Parse(q.Limit, q.Cursor)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	page, err := h.Files.List(c.Request.Context(), q.Owner, q.Parents, p)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *Handler) get(c *gin.Context) {
	f, err := h.Files.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, f)
}

type urlQuery struct {
	Variant string `form:"variant" binding:"omitempty,oneof=original thumb"`
}

func (h *Handler) url(c *gin.Context) {
	var q urlQuery
	if !httpx.BindQuery(c, &q) {
		return
	}
	l, err := h.Files.URL(c.Request.Context(), c.Param("id"), q.Variant)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, l)
}

func (h *Handler) delete(c *gin.Context) {
	if err := h.Files.Delete(c.Request.Context(), c.Param("id")); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
