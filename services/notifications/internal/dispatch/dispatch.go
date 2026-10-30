// Package dispatch turns a message and its recipients into in-app notifications and pending
// deliveries, honouring preferences. Every write is idempotent per (event, recipient, channel).
package dispatch

import (
	"context"
	"slices"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/prefs"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/store"
)

// Request is a message to deliver.
type Request struct {
	Message model.Message
	// Users are the recipients (Keycloak IDs); the actor and duplicates are removed.
	Users []string
	// AlertList also e-mails the alert mailing list (ALERT_EMAIL).
	AlertList bool
}

// Result counts what a dispatch created (duplicates excluded).
type Result struct {
	Notifications int `json:"notifications"`
	Deliveries    int `json:"deliveries"`
}

// Dispatcher writes notifications and deliveries.
type Dispatcher struct {
	Store *store.Store
	Prefs *prefs.Service
	Now   func() time.Time
}

// Recipients removes the actor, blanks and duplicates from users.
func Recipients(users []string, actor string) []string {
	out := []string{}
	for _, u := range users {
		if u != "" && u != actor && !slices.Contains(out, u) {
			out = append(out, u)
		}
	}
	return out
}

// Dispatch delivers r; unknown types are ignored.
func (d *Dispatcher) Dispatch(ctx context.Context, r Request) (Result, error) {
	t, ok := catalog.Get(r.Message.Type)
	if !ok {
		return Result{}, nil
	}
	if r.Message.Params == nil {
		r.Message.Params = map[string]string{}
	}
	users := Recipients(r.Users, r.Message.ActorID)
	// The recipient must get disciplinary notices, including when the actor is themself.
	if r.Message.Type == catalog.MembersBlameReceived && r.Message.ActorID != "" && slices.Contains(r.Users, r.Message.ActorID) {
		users = append(users, r.Message.ActorID)
	}
	chans, err := d.Prefs.Channels(ctx, users, t.ID)
	if err != nil {
		return Result{}, err
	}
	now := d.Now()
	var notes, dels []any
	var hookOwners []string
	for _, u := range users {
		for _, c := range chans[u] {
			switch c {
			case catalog.InApp:
				notes = append(notes, model.Notification{ID: ids.NewAt(now), UserID: u, EventID: r.Message.EventID, Type: t.ID,
					SiteID: r.Message.SiteID, Params: r.Message.Params, Link: r.Message.Link, CreatedAt: now})
			case catalog.Email:
				dels = append(dels, d.delivery(r.Message, catalog.Email, u, "", "", now))
			case catalog.Discord, catalog.Webhook:
				hookOwners = append(hookOwners, u)
			}
		}
	}
	hooks, err := d.webhooks(ctx, t, slices.Compact(hookOwners), chans)
	if err != nil {
		return Result{}, err
	}
	for _, w := range hooks {
		dels = append(dels, d.delivery(r.Message, catalog.Channel(w.Kind), w.OwnerID, w.ID, "", now))
	}
	if r.AlertList {
		dels = append(dels, d.delivery(r.Message, catalog.Email, "", "", model.TargetAlertList, now))
	}
	var res Result
	if res.Notifications, err = store.InsertIgnoringDuplicates(ctx, d.Store.Notifications, notes); err != nil {
		return res, err
	}
	if res.Deliveries, err = store.InsertIgnoringDuplicates(ctx, d.Store.Deliveries, dels); err != nil {
		return res, err
	}
	if res.Notifications+res.Deliveries == 0 {
		return res, nil
	}
	rec := store.Record(ctx, "notifications.notification.create", model.Notification{ID: "*"}.ARN().String()).
		WithRef("event", r.Message.EventID).WithRef("type", t.ID).
		WithRef("notifications", strconv.Itoa(res.Notifications)).WithRef("deliveries", strconv.Itoa(res.Deliveries))
	return res, d.Store.Audit(ctx, rec)
}

func (d *Dispatcher) delivery(m model.Message, c catalog.Channel, user, webhook, target string, now time.Time) model.Delivery {
	recipient := user
	switch {
	case webhook != "":
		recipient = webhook
	case target != "":
		recipient = target
	}
	return model.Delivery{ID: ids.NewAt(now), Key: model.DeliveryKey(m.EventID, recipient, c), Channel: c, UserID: user,
		WebhookID: webhook, Target: target, Message: m, Status: model.StatusPending, NextAttemptAt: now, CreatedAt: now, UpdatedAt: now}
}

// webhooks returns the active user webhooks matching the enabled channels of their owner, and
// the organisation webhooks subscribed to t.
func (d *Dispatcher) webhooks(ctx context.Context, t catalog.Type, owners []string, chans map[string][]catalog.Channel) ([]model.Webhook, error) {
	var out []model.Webhook
	if len(owners) > 0 {
		ws, err := store.Find[model.Webhook](ctx, d.Store.Webhooks, bson.D{{Key: "scope", Value: model.ScopeUser},
			{Key: "owner_id", Value: bson.D{{Key: "$in", Value: owners}}}, {Key: "active", Value: true}})
		if err != nil {
			return nil, err
		}
		for _, w := range ws {
			if slices.Contains(chans[w.OwnerID], catalog.Channel(w.Kind)) {
				out = append(out, w)
			}
		}
	}
	if !t.Org {
		return out, nil
	}
	ws, err := store.Find[model.Webhook](ctx, d.Store.Webhooks, bson.D{{Key: "scope", Value: model.ScopeOrganization},
		{Key: "active", Value: true}, {Key: "$or", Value: bson.A{
			bson.D{{Key: "types", Value: t.ID}}, bson.D{{Key: "types", Value: bson.D{{Key: "$size", Value: 0}}}},
		}}})
	return append(out, ws...), err
}
