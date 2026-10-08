// Package broadcasts stores the messages sent to every member and publishes them for dispatch.
package broadcasts

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/store"
)

// EventCreated is published on notifications.broadcast.v1 and consumed by the dispatcher.
const EventCreated = "notifications.broadcast.created"

// Input is a broadcast to send.
type Input struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	// Link is an optional intranet path ("/app/...").
	Link string `json:"link"`
}

// Data is the payload of notifications.broadcast.created.
type Data struct {
	BroadcastID string `json:"broadcast_id"`
	Title       string `json:"title"`
	Body        string `json:"body"`
	Link        string `json:"link,omitempty"`
}

// Service creates and lists broadcasts.
type Service struct {
	Store *store.Store
	Now   func() time.Time
}

// ValidLink reports whether l is empty or an intranet path (no scheme, no host).
func ValidLink(l string) bool {
	return l == "" || (strings.HasPrefix(l, "/") && !strings.HasPrefix(l, "//") && !strings.ContainsAny(l, "\\\r\n ") && len(l) <= 500)
}

// Create stores a broadcast sent by sender and publishes it (dispatched asynchronously).
func (s *Service) Create(ctx context.Context, in Input, sender string) (model.Broadcast, error) {
	in.Title, in.Body = strings.TrimSpace(in.Title), strings.TrimSpace(in.Body)
	fields := map[string]string{}
	if n := utf8.RuneCountInString(in.Title); n == 0 || n > 200 {
		fields["title"] = "invalid"
	}
	if n := utf8.RuneCountInString(in.Body); n == 0 || n > 4000 {
		fields["body"] = "invalid"
	}
	if !ValidLink(in.Link) {
		fields["link"] = "invalid"
	}
	if len(fields) > 0 {
		return model.Broadcast{}, problem.Validation(fields)
	}
	now := s.Now()
	b := model.Broadcast{ID: ids.NewAt(now), Title: in.Title, Body: in.Body, Link: in.Link, SenderID: sender, CreatedAt: now}
	rec := store.Record(ctx, "notifications.broadcast.send", b.ARN().String())
	err := s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		if _, err := s.Store.Broadcasts.InsertOne(ctx, b); err != nil {
			return err
		}
		return s.Store.Publish(ctx, EventCreated, b.ID, Data{BroadcastID: b.ID, Title: b.Title, Body: b.Body, Link: b.Link})
	})
	return b, err
}

// List returns a page of broadcasts, newest first.
func (s *Service) List(ctx context.Context, before string, limit int) ([]model.Broadcast, error) {
	return store.Page[model.Broadcast](ctx, s.Store.Broadcasts, bson.D{}, before, limit)
}
