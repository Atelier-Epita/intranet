// Package delivery sends pending deliveries on their channel, with retries and backoff.
package delivery

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/store"
)

// EventFailed is published when a delivery is given up.
const EventFailed = "notifications.delivery.failed"

// Sender sends one delivery on a channel.
type Sender interface {
	Send(ctx context.Context, d model.Delivery) error
}

// PermanentError marks a failure that retrying cannot fix (no address, webhook gone, 4xx).
type PermanentError struct{ Reason string }

func (e *PermanentError) Error() string { return "permanent delivery failure: " + e.Reason }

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

// Permanent returns a PermanentError.
func Permanent(reason string) error { return &PermanentError{Reason: reason} }

// Reason returns a short, PII-free error class for the delivery log.
func Reason(err error) string {
	if pe, ok := errors.AsType[*PermanentError](err); ok {
		return pe.Reason
	}
	if te, ok := errors.AsType[*TransientError](err); ok {
		return te.Reason
	}
	return "error"
}

// TransientError is a retryable failure with a short reason (e.g. "http_503", "smtp_421").
type TransientError struct{ Reason string }

func (e *TransientError) Error() string { return "delivery failure: " + e.Reason }

// Transient returns a TransientError.
func Transient(reason string) error { return &TransientError{Reason: reason} }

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
	// MaxAttempts before a delivery is marked failed; Backoff is the first retry delay (doubled
	// each attempt, capped at MaxBackoff); Lease is how long a claimed delivery stays reserved.
	MaxAttempts int
	Backoff     time.Duration
	MaxBackoff  time.Duration
	Lease       time.Duration
	// Batch caps the deliveries sent per run; Spacing rate-limits a channel (e.g. e-mail).
	Batch   int
	Spacing map[catalog.Channel]time.Duration
	Now     func() time.Time
	Sleep   func(ctx context.Context, d time.Duration) error
	Log     *slog.Logger

	last map[catalog.Channel]time.Time
}

// claim reserves the next due delivery; found is false when none is due.
func (w *Worker) claim(ctx context.Context) (model.Delivery, bool, error) {
	now := w.Now()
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
	if wait := w.last[c].Add(gap).Sub(w.Now()); wait > 0 {
		if err := w.Sleep(ctx, wait); err != nil {
			return err
		}
	}
	w.last[c] = w.Now()
	return nil
}

// complete records the outcome of an attempt.
func (w *Worker) complete(ctx context.Context, d model.Delivery, sendErr error) error {
	now := w.Now()
	if sendErr == nil {
		_, err := w.Store.Deliveries.UpdateOne(ctx, store.ByID(d.ID), bson.D{{Key: "$set", Value: bson.D{
			{Key: "status", Value: model.StatusSent}, {Key: "sent_at", Value: now}, {Key: "updated_at", Value: now},
			{Key: "last_error", Value: ""}, {Key: "lease_until", Value: time.Time{}},
		}}})
		return err
	}
	reason := Reason(sendErr)
	w.Log.WarnContext(ctx, "delivery failed", "delivery", d.ID, "channel", d.Channel, "attempt", d.Attempts, "reason", reason)
	_, permanent := errors.AsType[*PermanentError](sendErr)
	if !permanent && d.Attempts < w.MaxAttempts {
		delay := min(w.Backoff<<min(d.Attempts-1, 20), w.MaxBackoff)
		_, err := w.Store.Deliveries.UpdateOne(ctx, store.ByID(d.ID), bson.D{{Key: "$set", Value: bson.D{
			{Key: "next_attempt_at", Value: now.Add(delay)}, {Key: "lease_until", Value: time.Time{}},
			{Key: "last_error", Value: reason}, {Key: "updated_at", Value: now},
		}}})
		return err
	}
	data := FailedData{DeliveryID: d.ID, EventID: d.Message.EventID, Type: d.Message.Type, Channel: d.Channel,
		UserID: d.UserID, WebhookID: d.WebhookID, Attempts: d.Attempts, Reason: reason}
	return mongox.WithTransaction(ctx, w.Store.Client, func(ctx context.Context) error {
		if _, err := w.Store.Deliveries.UpdateOne(ctx, store.ByID(d.ID), bson.D{{Key: "$set", Value: bson.D{
			{Key: "status", Value: model.StatusFailed}, {Key: "lease_until", Value: time.Time{}},
			{Key: "last_error", Value: reason}, {Key: "updated_at", Value: now},
		}}}); err != nil {
			return err
		}
		return w.Store.Publish(ctx, EventFailed, d.ID, data)
	})
}
