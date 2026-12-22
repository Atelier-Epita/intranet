// Package delivery sends pending deliveries on their channel, with retries and backoff.
package delivery

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/clients"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/store"
)

// EventFailed is published when a delivery is given up.
const EventFailed = "notifications.delivery.failed"

// Sender sends one delivery on a channel.
type Sender interface {
	Send(ctx context.Context, d model.Delivery) error
}

// Error is a failed attempt with a short, PII-free reason for the delivery log (e.g. "http_503").
type Error struct {
	Reason string
	// Permanent failures cannot be fixed by retrying (no address, webhook gone, 4xx).
	Permanent bool
}

func (e *Error) Error() string { return "delivery failure: " + e.Reason }

// Permanent returns an Error that is not retried.
func Permanent(reason string) error { return &Error{Reason: reason, Permanent: true} }

// Transient returns an Error to retry.
func Transient(reason string) error { return &Error{Reason: reason} }

// Reason returns the reason of err for the delivery log.
func Reason(err error) string {
	if e, ok := errors.AsType[*Error](err); ok {
		return e.Reason
	}
	return "error"
}

// Contacts resolves member contacts.
type Contacts interface {
	Contact(ctx context.Context, id string) (clients.Contact, bool, error)
}

// Reach returns the contact of a member, or a failure when they left (deleted members included,
// until they are restored).
func Reach(ctx context.Context, cs Contacts, userID string) (clients.Contact, error) {
	c, found, err := cs.Contact(ctx, userID)
	switch {
	case err != nil:
		return c, Transient("members_unavailable")
	case !found || !c.Reachable():
		return c, Permanent("member_unreachable")
	}
	return c, nil
}

// Sleep waits for d or until ctx ends.
func Sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// Settings holds the retry settings of the queue.
type Settings struct {
	// MaxAttempts before a delivery is marked failed; Backoff is the first retry delay (doubled
	// each attempt, capped at MaxBackoff).
	MaxAttempts int
	Backoff     time.Duration
	MaxBackoff  time.Duration
	// Batch caps the deliveries sent per run.
	Batch int
}

// FailedData is the payload of notifications.delivery.failed (identifiers only).
type FailedData struct {
	DeliveryID string          `json:"delivery_id"`
	EventID    string          `json:"event_id"`
	Type       string          `json:"type"`
	Channel    catalog.Channel `json:"channel"`
	UserID     string          `json:"user_id,omitempty"`
	WebhookID  string          `json:"webhook_id,omitempty"`
	Attempts   int             `json:"attempts"`
	Reason     string          `json:"reason"`
}

// Worker drains the delivery queue.
type Worker struct {
	Store   *store.Store
	Senders map[catalog.Channel]Sender
	Settings
	// Lease is how long a claimed delivery stays reserved; Spacing rate-limits a channel (e.g. e-mail).
	Lease   time.Duration
	Spacing map[catalog.Channel]time.Duration
	Clock   clock.Func
	Sleep   func(ctx context.Context, d time.Duration) error
	Log     *slog.Logger

	last map[catalog.Channel]time.Time
}

// claim reserves the next due delivery; found is false when none is due.
func (w *Worker) claim(ctx context.Context) (model.Delivery, bool, error) {
	now := w.Clock.Now()
	var d model.Delivery
	err := w.Store.Deliveries.FindOneAndUpdate(ctx, bson.D{
		{Key: "status", Value: model.StatusPending}, {Key: "next_attempt_at", Value: bson.D{{Key: "$lte", Value: now}}},
		{Key: "lease_until", Value: bson.D{{Key: "$lte", Value: now}}},
	}, bson.D{
		{Key: "$set", Value: bson.D{{Key: "lease_until", Value: now.Add(w.Lease)}, {Key: "updated_at", Value: now}}},
		{Key: "$inc", Value: bson.D{{Key: "attempts", Value: 1}}},
	}, options.FindOneAndUpdate().SetSort(bson.D{{Key: "next_attempt_at", Value: 1}}).SetReturnDocument(options.After)).Decode(&d)
	if mongox.IsNotFound(err) {
		return d, false, nil
	}
	return d, err == nil, err
}

// Run sends up to Batch due deliveries and returns how many were processed.
func (w *Worker) Run(ctx context.Context) (int, error) {
	n := 0
	for n < w.Batch {
		d, found, err := w.claim(ctx)
		if err != nil || !found {
			return n, err
		}
		n++
		if err := w.space(ctx, d.Channel); err != nil {
			return n, err
		}
		if err := w.complete(ctx, d, w.send(ctx, d)); err != nil {
			return n, err
		}
	}
	return n, nil
}

func (w *Worker) send(ctx context.Context, d model.Delivery) error {
	s, ok := w.Senders[d.Channel]
	if !ok {
		return Permanent("channel_disabled")
	}
	return s.Send(ctx, d)
}

// space waits until the channel spacing since the previous send has elapsed.
func (w *Worker) space(ctx context.Context, c catalog.Channel) error {
	gap := w.Spacing[c]
	if gap <= 0 {
		return nil
	}
	if w.last == nil {
		w.last = map[catalog.Channel]time.Time{}
	}
	if wait := w.last[c].Add(gap).Sub(w.Clock.Now()); wait > 0 {
		if err := w.Sleep(ctx, wait); err != nil {
			return err
		}
	}
	w.last[c] = w.Clock.Now()
	return nil
}

// complete records the outcome of an attempt.
func (w *Worker) complete(ctx context.Context, d model.Delivery, sendErr error) error {
	now := w.Clock.Now()
	if sendErr == nil {
		_, err := w.Store.Deliveries.UpdateOne(ctx, mongox.ByID(d.ID), bson.D{{Key: "$set", Value: bson.D{
			{Key: "status", Value: model.StatusSent}, {Key: "sent_at", Value: now}, {Key: "updated_at", Value: now},
			{Key: "last_error", Value: ""}, {Key: "lease_until", Value: time.Time{}},
		}}})
		return err
	}
	reason := Reason(sendErr)
	w.Log.WarnContext(ctx, "delivery failed", "delivery", d.ID, "channel", d.Channel, "attempt", d.Attempts, "reason", reason)
	e, ok := errors.AsType[*Error](sendErr)
	if (!ok || !e.Permanent) && d.Attempts < w.MaxAttempts {
		delay := min(w.Backoff<<min(d.Attempts-1, 20), w.MaxBackoff)
		_, err := w.Store.Deliveries.UpdateOne(ctx, mongox.ByID(d.ID), bson.D{{Key: "$set", Value: bson.D{
			{Key: "next_attempt_at", Value: now.Add(delay)}, {Key: "lease_until", Value: time.Time{}},
			{Key: "last_error", Value: reason}, {Key: "updated_at", Value: now},
		}}})
		return err
	}
	data := FailedData{DeliveryID: d.ID, EventID: d.Message.EventID, Type: d.Message.Type, Channel: d.Channel,
		UserID: d.UserID, WebhookID: d.WebhookID, Attempts: d.Attempts, Reason: reason}
	return w.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		_, err := w.Store.Deliveries.UpdateOne(ctx, mongox.ByID(d.ID), bson.D{{Key: "$set", Value: bson.D{
			{Key: "status", Value: model.StatusFailed}, {Key: "lease_until", Value: time.Time{}},
			{Key: "last_error", Value: reason}, {Key: "updated_at", Value: now},
		}}})
		return docstore.Effects{Events: []docstore.Event{{Type: EventFailed, Subject: d.ID, Data: data}}}, err
	})
}
