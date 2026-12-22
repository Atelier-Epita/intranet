package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/broadcasts"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
)

func (h *Handler) canBroadcast(c *gin.Context) bool {
	if err := h.Authz.Check(c.Request.Context(), PermBroadcastSend, model.BroadcastARN(arn.Wildcard)); err != nil {
		httpx.Fail(c, err)
		return false
	}
	return true
}

func (h *Handler) listBroadcasts(c *gin.Context) {
	limit, before, ok := httpx.PageParams(c)
	if !ok || !h.canBroadcast(c) {
		return
	}
	bs, err := h.Broadcasts.List(c.Request.Context(), before, limit+1)
	httpx.WritePage(c, bs, err, limit, func(b model.Broadcast) string { return b.ID })
}

func (h *Handler) createBroadcast(c *gin.Context) {
	if !requireUser(c) || !h.canBroadcast(c) {
		return
	}
	var in broadcasts.Input
	if !httpx.BindJSON(c, &in) {
		return
	}
	ctx := c.Request.Context()
	b, err := h.Broadcasts.Create(ctx, in, principal.FromContext(ctx).UserID()) //nolint:forbidigo // attribution
	httpx.Write(c, http.StatusAccepted, b, err)
}
