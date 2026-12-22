// Package api exposes the notifications REST API under /v1/notifications and the Alertmanager
// receiver under /internal/v1/alerts.
//
// Authorization: users manage their own notifications, preferences and personal webhooks (no
// grant needed, the principal must be a user or a user API key). Organisation webhooks need
// notifications.webhook.manage and broadcasts notifications.broadcast.send, checked on
// atl:notifications:*:webhook/<id|*> and atl:notifications:*:broadcast/*.
package api

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/broadcasts"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/inbox"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/prefs"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/sources"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/store"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/webhooks"
)

// Permissions (see pkg/catalog).
const (
	PermWebhookManage = "notifications.webhook.manage"
	PermBroadcastSend = "notifications.broadcast.send"
)

// Tester delivers a test message to a webhook synchronously.
type Tester interface {
	Deliver(ctx context.Context, w model.Webhook, deliveryID string, m model.Message) error
}

// AlertHandler dispatches Alertmanager alerts.
type AlertHandler interface {
	Handle(ctx context.Context, b sources.AlertBatch) (int, error)
}

// Handler serves the API.
type Handler struct {
	Store      *store.Store
	Inbox      *inbox.Service
	Prefs      *prefs.Service
	Webhooks   *webhooks.Service
	Broadcasts *broadcasts.Service
	Authz      authzclient.Authorizer
	Tester     Tester
	Alerts     AlertHandler
	// AlertToken, when set, is the bearer token Alertmanager must send.
	AlertToken string
	Clock      clock.Func
}

// Register mounts the routes.
func (h *Handler) Register(r gin.IRouter) {
	g := r.Group("/v1/notifications", principal.RequireAuth())
	g.GET("", h.list)
	g.GET("/unread-count", h.unreadCount)
	g.POST("/read-all", h.readAll)
	g.POST("/:id/read", h.read)
	g.GET("/preferences", h.getPrefs)
	g.PUT("/preferences", h.putPrefs)
	g.GET("/webhooks", h.listWebhooks)
	g.POST("/webhooks", h.createWebhook)
	g.GET("/webhooks/:id", h.getWebhook)
	g.PATCH("/webhooks/:id", h.updateWebhook)
	g.DELETE("/webhooks/:id", h.deleteWebhook)
	g.POST("/webhooks/:id/test", h.testWebhook)
	g.GET("/deliveries", h.listDeliveries)
	g.GET("/broadcasts", h.listBroadcasts)
	g.POST("/broadcasts", h.createBroadcast)
	r.POST("/internal/v1/alerts", h.alerts)
}

// sessionUser returns the signed-in user, or fails with 403. The inbox, the preferences and the
// personal webhooks have no permission, so API keys cannot hold a scope for them.
func sessionUser(c *gin.Context) (string, bool) {
	id := principal.FromContext(c.Request.Context()).SessionUserID()
	if id == "" {
		httpx.Fail(c, problem.Forbidden("a user session is required"))
	}
	return id, id != ""
}

// requireUser fails with 403 for project keys and services; it does not grant anything.
func requireUser(c *gin.Context) bool {
	ok := principal.FromContext(c.Request.Context()).UserID() != "" //nolint:forbidigo // refuses other principals
	if !ok {
		httpx.Fail(c, problem.Forbidden("a user principal is required"))
	}
	return ok
}

// locale returns the rendering locale: ?locale=, then Accept-Language, then French.
func locale(c *gin.Context) string {
	if l := c.Query("locale"); l != "" {
		return catalog.Locale(l)
	}
	if strings.HasPrefix(strings.ToLower(c.GetHeader("Accept-Language")), "en") {
		return "en"
	}
	return catalog.Locales[0]
}
