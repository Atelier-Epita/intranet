package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/delivery"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/webhooks"
)

// canManage allows the signed-in owner of a user webhook, and holders of notifications.webhook.manage on
// organisation webhooks. Other users' webhooks are reported as not found.
func (h *Handler) canManage(ctx context.Context, w model.Webhook) error {
	if w.Scope == model.ScopeUser {
		if uid := principal.FromContext(ctx).SessionUserID(); uid != "" && w.OwnerID == uid {
			return nil
		}
		return webhooks.ErrNotFound
	}
	return h.Authz.Check(ctx, PermWebhookManage, w.ARN())
}

// loadWebhook returns the webhook id, which the caller must manage.
func (h *Handler) loadWebhook(c *gin.Context, id string) (model.Webhook, bool) {
	if !requireUser(c) {
		return model.Webhook{}, false
	}
	ctx := c.Request.Context()
	w, err := h.Webhooks.Get(ctx, id)
	if err == nil {
		err = h.canManage(ctx, w)
	}
	if err != nil {
		httpx.Fail(c, err)
	}
	return w, err == nil
}

// webhookOwner authorizes managing the webhooks of scope and returns their owner, empty for the
// organisation.
func (h *Handler) webhookOwner(c *gin.Context, scope string) (string, bool) {
	if scope != model.ScopeOrganization {
		return sessionUser(c)
	}
	err := h.Authz.Check(c.Request.Context(), PermWebhookManage, model.WebhookARN(arn.Wildcard))
	if err != nil {
		httpx.Fail(c, err)
	}
	return "", err == nil
}

func (h *Handler) listWebhooks(c *gin.Context) {
	if !requireUser(c) {
		return
	}
	limit, before, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	scope := model.ScopeUser
	if c.Query("scope") == model.ScopeOrganization {
		scope = model.ScopeOrganization
	}
	owner, ok := h.webhookOwner(c, scope)
	if !ok {
		return
	}
	vs, err := h.Webhooks.List(c.Request.Context(), scope, owner, before, limit+1)
	httpx.WritePage(c, vs, err, limit, func(v webhooks.View) string { return v.ID })
}

func (h *Handler) createWebhook(c *gin.Context) {
	var in webhooks.Input
	if !requireUser(c) || !httpx.BindJSON(c, &in) {
		return
	}
	if in.Scope == "" {
		in.Scope = model.ScopeUser
	}
	owner, ok := h.webhookOwner(c, in.Scope)
	if !ok {
		return
	}
	v, err := h.Webhooks.Create(c.Request.Context(), in, owner)
	httpx.Write(c, http.StatusCreated, v, err)
}

func (h *Handler) getWebhook(c *gin.Context) {
	if w, ok := h.loadWebhook(c, c.Param("id")); ok {
		c.JSON(http.StatusOK, webhooks.ViewOf(w))
	}
}

func (h *Handler) updateWebhook(c *gin.Context) {
	w, ok := h.loadWebhook(c, c.Param("id"))
	if !ok {
		return
	}
	var p webhooks.Patch
	if !httpx.BindJSON(c, &p) {
		return
	}
	v, err := h.Webhooks.Update(c.Request.Context(), w, p)
	httpx.Write(c, http.StatusOK, v, err)
}

func (h *Handler) deleteWebhook(c *gin.Context) {
	if w, ok := h.loadWebhook(c, c.Param("id")); ok {
		httpx.NoContent(c, h.Webhooks.Delete(c.Request.Context(), w))
	}
}

// testWebhook sends a test notification synchronously and logs it as a delivery.
func (h *Handler) testWebhook(c *gin.Context) {
	w, ok := h.loadWebhook(c, c.Param("id"))
	if !ok {
		return
	}
	ctx := c.Request.Context()
	now := h.Clock.Now()
	d := model.Delivery{ID: ids.NewAt(now), Channel: catalog.Channel(w.Kind), UserID: w.OwnerID, WebhookID: w.ID,
		Message: model.Message{EventID: "test:" + ids.NewAt(now), Type: catalog.WebhookTest, Params: map[string]string{},
			Link: "/app/notifications", OccurredAt: now},
		Status: model.StatusSent, Attempts: 1, CreatedAt: now, UpdatedAt: now, SentAt: &now}
	d.Key = model.DeliveryKey(d.Message.EventID, w.ID, d.Channel)
	err := h.Tester.Deliver(ctx, w, d.ID, d.Message)
	if err != nil {
		d.Status, d.SentAt, d.LastError = model.StatusFailed, nil, delivery.Reason(err)
	}
	rec := h.Store.Record(ctx, "notifications.webhook.test", w.ARN().String())
	err = h.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		_, err := h.Store.Deliveries.InsertOne(ctx, d)
		return err
	})
	httpx.Write(c, http.StatusOK, gin.H{"delivery_id": d.ID, "status": d.Status, "error": d.LastError}, err)
}

// deliveryView is a delivery log entry.
type deliveryView struct {
	model.Delivery
	Title string `json:"title"`
}

// listDeliveries returns the delivery log: the caller's deliveries, or those of one webhook the
// caller manages (?webhook=).
func (h *Handler) listDeliveries(c *gin.Context) {
	if !requireUser(c) {
		return
	}
	limit, before, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	var f bson.D
	if id := c.Query("webhook"); id != "" {
		if _, ok := h.loadWebhook(c, id); !ok {
			return
		}
		f = bson.D{{Key: "webhook_id", Value: id}}
	} else {
		uid, ok := sessionUser(c)
		if !ok {
			return
		}
		f = bson.D{{Key: "user_id", Value: uid}}
	}
	if s := c.Query("status"); s != "" {
		f = append(f, bson.E{Key: "status", Value: s})
	}
	ds, err := mongox.PageDesc[model.Delivery](c.Request.Context(), h.Store.Deliveries, f, before, limit+1)
	loc := locale(c)
	views := make([]deliveryView, len(ds))
	for i, d := range ds {
		title, _ := catalog.Render(d.Message.Type, loc, d.Message.Params)
		views[i] = deliveryView{Delivery: d, Title: title}
	}
	httpx.WritePage(c, views, err, limit, func(v deliveryView) string { return v.ID })
}
