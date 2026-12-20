package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

func uid(c *gin.Context) string { return principal.FromContext(c.Request.Context()).ID }

func (h *Handler) getLink(c *gin.Context) {
	v, err := h.Links.Get(c.Request.Context(), uid(c))
	respond(c, v, err)
}

type startView struct {
	AuthorizeURL string `json:"authorize_url"`
}

func (h *Handler) startLink(c *gin.Context) {
	u, err := h.Links.Start(c.Request.Context(), uid(c))
	respond(c, startView{AuthorizeURL: u}, err)
}

type callbackBody struct {
	Code  string `json:"code" binding:"required,max=512"`
	State string `json:"state" binding:"required,max=128"`
}

func (h *Handler) callback(c *gin.Context) {
	var b callbackBody
	if !httpx.BindJSON(c, &b) {
		return
	}
	ctx, user := c.Request.Context(), uid(c)
	v, err := h.Links.Callback(ctx, user, b.Code, b.State)
	if err == nil {
		h.coalesced(ctx, "user:"+user, "account linked", func(ctx context.Context) error { return h.Roles.ReconcileUser(ctx, user) })
	}
	respond(c, v, err)
}

func (h *Handler) unlink(c *gin.Context) {
	if err := h.Links.Unlink(c.Request.Context(), uid(c)); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
