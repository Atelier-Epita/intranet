// Package api exposes the shortlinks REST API (/v1/shortlinks), reserved to user sessions: a link
// grants nothing by itself, the target page runs its own permission checks.
package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/shortlinks/internal/link"
)

// Links is the link service used by the handlers.
type Links interface {
	Create(ctx context.Context, path string) (link.Link, error)
	Get(ctx context.Context, id string) (link.Link, error)
}

// Handler serves the API.
type Handler struct {
	Links Links
}

// Register mounts the routes.
func (h *Handler) Register(r gin.IRouter) {
	g := r.Group("/v1/shortlinks", principal.RequireAuth(), requireUser)
	g.POST("", h.create)
	g.GET("/:id", h.get)
}

// requireUser only lets user sessions through (not API keys nor services): links are meant to be
// opened in a browser, and keeping keys out stops automated walks through the ID space.
func requireUser(c *gin.Context) {
	if principal.FromContext(c.Request.Context()).Kind != principal.KindUser {
		httpx.Fail(c, problem.Forbidden("a user session is required"))
		c.Abort()
		return
	}
	c.Next()
}

type createBody struct {
	Path string `json:"path" binding:"required,max=2048"`
}

func (h *Handler) create(c *gin.Context) {
	var b createBody
	if !httpx.BindJSON(c, &b) {
		return
	}
	l, err := h.Links.Create(c.Request.Context(), b.Path)
	respond(c, l, err)
}

func (h *Handler) get(c *gin.Context) {
	l, err := h.Links.Get(c.Request.Context(), c.Param("id"))
	respond(c, l, err)
}

func respond(c *gin.Context, l link.Link, err error) {
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, l)
}
