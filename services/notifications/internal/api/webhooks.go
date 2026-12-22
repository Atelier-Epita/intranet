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
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/delivery"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/inbox"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/store"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/webhooks"
)

var errWebhookNotFound = problem.NotFound("webhook_not_found", "webhook not found")

// canManage allows the signed-in owner of a user webhook, and holders of notifications.webhook.manage on
// organisation webhooks. Other users' webhooks are reported as not found.
func (h *Handler) canManage(ctx context.Context, w model.Webhook) error {
	if w.Scope == model.ScopeUser {
		if uid := principal.FromContext(ctx).SessionUserID(); uid != "" && w.OwnerID == uid {
			return nil
		}
		return errWebhookNotFound
	}
	return h.Authz.Check(ctx, PermWebhookManage, w.ARN())
}

// loadWebhook returns the manageable webhook of the path.
func (h *Handler) loadWebhook(c *gin.Context) (model.Webhook, bool) {
	if _, ok := user(c); !ok {
		return model.Webhook{}, false
	}
	ctx := c.Request.Context()
	w, err := h.Webhooks.Get(ctx, c.Param("id"))
	if err == nil {
		err = h.canManage(ctx, w)
	}
	if err != nil {
		httpx.Fail(c, err)
		return w, false
	}
	return w, true
}

func (h *Handler) listWebhooks(c *gin.Context) {
	if _, ok := user(c); !ok {
		return
	}
	p, before, ok := params(c)
	if !ok {
		return
	}
	scope, owner := model.ScopeUser, ""
	if c.Query("scope") == model.ScopeOrganization {
		if err := h.Authz.Check(c.Request.Context(), PermWebhookManage, model.WebhookARN(arn.Wildcard)); err != nil {
			httpx.Fail(c, err)
			return
		}
		scope = model.ScopeOrganization
	} else if owner, ok = sessionUser(c); !ok {
		return
	}
	vs, err := h.Webhooks.List(c.Request.Context(), scope, owner, before, p.Limit+1)
	page(c, vs, err, p.Limit, func(v webhooks.View) string { return v.ID })
}

func (h *Handler) createWebhook(c *gin.Context) {
	if _, ok := user(c); !ok {
		return
	}
	var in webhooks.Input
	if !httpx.BindJSON(c, &in) {
		return
	}
	ctx := c.Request.Context()
	owner := ""
	if in.Scope == "" {
		in.Scope = model.ScopeUser
	}
	if in.Scope == model.ScopeOrganization {
		if err := h.Authz.Check(ctx, PermWebhookManage, model.WebhookARN(arn.Wildcard)); err != nil {
			httpx.Fail(c, err)
			return
		}
	} else {
		var ok bool
		if owner, ok = sessionUser(c); !ok {
			return
		}
	}
	v, err := h.Webhooks.Create(ctx, in, owner)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, v)
}

func (h *Handler) getWebhook(c *gin.Context) {
	if w, ok := h.loadWebhook(c); ok {
		c.JSON(http.StatusOK, webhooks.ViewOf(w))
	}
}

func (h *Handler) updateWebhook(c *gin.Context) {
	w, ok := h.loadWebhook(c)
	if !ok {
		return
	}
	var p webhooks.Patch
	if !httpx.BindJSON(c, &p) {
		return
	}
	v, err := h.Webhooks.Update(c.Request.Context(), w, p)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}

func (h *Handler) deleteWebhook(c *gin.Context) {
	if w, ok := h.loadWebhook(c); ok {
		noContent(c, h.Webhooks.Delete(c.Request.Context(), w))
	}
}

// testWebhook sends a test notification synchronously and logs it as a delivery.
func (h *Handler) testWebhook(c *gin.Context) {
	w, ok := h.loadWebhook(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	now := h.Now()
	d := model.Delivery{ID: ids.NewAt(now), Channel: catalog.Channel(w.Kind), UserID: w.OwnerID, WebhookID: w.ID,
		Message: model.Message{EventID: "test:" + ids.NewAt(now), Type: catalog.WebhookTest, Params: map[string]string{},
			Link: "/app/notifications", OccurredAt: now},
		Status: model.StatusSent, Attempts: 1, CreatedAt: now, UpdatedAt: now, SentAt: &now}
	d.Key = model.DeliveryKey(d.Message.EventID, w.ID, d.Channel)
	err := h.Tester.Deliver(ctx, w, d.ID, d.Message)
	if err != nil {
		d.Status, d.SentAt, d.LastError = model.StatusFailed, nil, delivery.Reason(err)
	}
	rec := store.Record(ctx, "notifications.webhook.test", w.ARN().String())
	if err := h.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		_, err := h.Store.Deliveries.InsertOne(ctx, d)
		return err
	}); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"delivery_id": d.ID, "status": d.Status, "error": d.LastError})
}

// listDeliveries returns the delivery log: the caller's deliveries, or those of one webhook the
// caller manages (?webhook=).
func (h *Handler) listDeliveries(c *gin.Context) {
	if _, ok := user(c); !ok {
		return
	}
	p, before, ok := params(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	var f bson.D
	if id := c.Query("webhook"); id != "" {
		w, err := h.Webhooks.Get(ctx, id)
		if err == nil {
			err = h.canManage(ctx, w)
		}
		if err != nil {
			httpx.Fail(c, err)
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
	ds, err := store.Page[model.Delivery](ctx, h.Store.Deliveries, f, before, p.Limit+1)
	loc := locale(c)
	views := make([]deliveryView, len(ds))
	for i, d := range ds {
		views[i] = deliveryView{Delivery: d, Title: inbox.Render(model.Notification{Type: d.Message.Type, Params: d.Message.Params}, loc).Title}
	}
	page(c, views, err, p.Limit, func(v deliveryView) string { return v.ID })
}
