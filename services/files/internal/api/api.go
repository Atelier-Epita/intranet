// Package api exposes the files REST API.
package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/files/internal/file"
)

// Files is the files service used by the handlers.
type Files interface {
	Upload(ctx context.Context, in file.Upload) (file.File, error)
	Get(ctx context.Context, id string) (file.File, error)
	List(ctx context.Context, owner string, parents []string, after string, limit int) ([]file.File, error)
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
}

func (h *Handler) list(c *gin.Context) {
	var q listQuery
	if !httpx.BindQuery(c, &q) {
		return
	}
	limit, after, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	files, err := h.Files.List(c.Request.Context(), q.Owner, q.Parents, after, limit+1)
	httpx.WritePage(c, files, err, limit, func(f file.File) string { return f.ID })
}

func (h *Handler) get(c *gin.Context) {
	f, err := h.Files.Get(c.Request.Context(), c.Param("id"))
	httpx.Write(c, http.StatusOK, f, err)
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
	c.Header("Cache-Control", "no-store")
	httpx.Write(c, http.StatusOK, l, err)
}

func (h *Handler) delete(c *gin.Context) {
	httpx.NoContent(c, h.Files.Delete(c.Request.Context(), c.Param("id")))
}
