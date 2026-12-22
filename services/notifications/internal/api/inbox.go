package api

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/clients"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/inbox"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/prefs"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/sources"
)

func (h *Handler) list(c *gin.Context) {
	uid, ok := sessionUser(c)
	if !ok {
		return
	}
	p, before, ok := params(c)
	if !ok {
		return
	}
	ns, err := h.Inbox.List(c.Request.Context(), uid, c.Query("unread") == "true", before, p.Limit+1)
	loc := locale(c)
	views := make([]inbox.View, len(ns))
	for i, n := range ns {
		views[i] = inbox.Render(n, loc)
	}
	page(c, views, err, p.Limit, func(v inbox.View) string { return v.ID })
}

func (h *Handler) unreadCount(c *gin.Context) {
	uid, ok := sessionUser(c)
	if !ok {
		return
	}
	n, err := h.Inbox.UnreadCount(c.Request.Context(), uid)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"count": n})
}

func (h *Handler) read(c *gin.Context) {
	if uid, ok := sessionUser(c); ok {
		noContent(c, h.Inbox.MarkRead(c.Request.Context(), uid, c.Param("id")))
	}
}

func (h *Handler) readAll(c *gin.Context) {
	uid, ok := sessionUser(c)
	if !ok {
		return
	}
	n, err := h.Inbox.MarkAllRead(c.Request.Context(), uid)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"updated": n})
}

func (h *Handler) getPrefs(c *gin.Context) {
	uid, ok := sessionUser(c)
	if !ok {
		return
	}
	p, err := h.Prefs.Get(c.Request.Context(), uid)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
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
	var out prefs.Preferences
	out, err := h.Prefs.Get(ctx, uid)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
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
	ctx := principal.WithContext(c.Request.Context(), principal.Principal{ID: clients.ServiceID, Kind: principal.KindService,
		RequestID: principal.FromContext(c.Request.Context()).RequestID})
	n, err := h.Alerts.Handle(ctx, b)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"processed": n})
}

// deliveryView is a delivery log entry.
type deliveryView struct {
	model.Delivery
	Title string `json:"title"`
}
