package api

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/inbox"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/sources"
)

func (h *Handler) list(c *gin.Context) {
	uid, ok := sessionUser(c)
	if !ok {
		return
	}
	limit, before, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	ns, err := h.Inbox.List(c.Request.Context(), uid, c.Query("unread") == "true", before, limit+1)
	loc := locale(c)
	views := make([]inbox.View, len(ns))
	for i, n := range ns {
		views[i] = inbox.Render(n, loc)
	}
	httpx.WritePage(c, views, err, limit, func(v inbox.View) string { return v.ID })
}

func (h *Handler) unreadCount(c *gin.Context) {
	uid, ok := sessionUser(c)
	if !ok {
		return
	}
	n, err := h.Inbox.UnreadCount(c.Request.Context(), uid)
	httpx.Write(c, http.StatusOK, gin.H{"count": n}, err)
}

func (h *Handler) read(c *gin.Context) {
	if uid, ok := sessionUser(c); ok {
		httpx.NoContent(c, h.Inbox.MarkRead(c.Request.Context(), uid, c.Param("id")))
	}
}

func (h *Handler) readAll(c *gin.Context) {
	uid, ok := sessionUser(c)
	if !ok {
		return
	}
	n, err := h.Inbox.MarkAllRead(c.Request.Context(), uid)
	httpx.Write(c, http.StatusOK, gin.H{"updated": n}, err)
}

func (h *Handler) getPrefs(c *gin.Context) {
	uid, ok := sessionUser(c)
	if !ok {
		return
	}
	p, err := h.Prefs.Get(c.Request.Context(), uid)
	httpx.Write(c, http.StatusOK, p, err)
}

type prefsInput struct {
	// Types maps a type to its channels; null resets the type to its defaults.
	Types map[string][]catalog.Channel `json:"types" binding:"required,max=64"`
}

func (h *Handler) putPrefs(c *gin.Context) {
	uid, ok := sessionUser(c)
	if !ok {
		return
	}
	var in prefsInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	ctx := c.Request.Context()
	if err := h.Prefs.Set(ctx, uid, in.Types); err != nil {
		httpx.Fail(c, err)
		return
	}
	out, err := h.Prefs.Get(ctx, uid)
	httpx.Write(c, http.StatusOK, out, err)
}

// alerts receives Alertmanager webhooks (never routed by the gateway; optional bearer token).
func (h *Handler) alerts(c *gin.Context) {
	if h.AlertToken != "" {
		got := []byte(c.GetHeader("Authorization"))
		if subtle.ConstantTimeCompare(got, []byte("Bearer "+h.AlertToken)) != 1 {
			httpx.Fail(c, problem.Unauthorized("invalid alert token"))
			return
		}
	}
	var b sources.AlertBatch
	if !httpx.BindJSON(c, &b) {
		return
	}
	ctx := principal.ServiceContext(c.Request.Context(), model.Service)
	n, err := h.Alerts.Handle(ctx, b)
	httpx.Write(c, http.StatusOK, gin.H{"processed": n}, err)
}
