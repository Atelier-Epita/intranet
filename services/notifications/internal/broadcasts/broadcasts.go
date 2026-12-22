// Package broadcasts stores the messages sent to every member and publishes them for dispatch.
package broadcasts

import (
	"context"
	"strings"
	"unicode/utf8"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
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
	Clock clock.Func
}

// validLink reports whether l is empty or an intranet path (no scheme, no host).
func validLink(l string) bool {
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
	if !validLink(in.Link) {
		fields["link"] = "invalid"
	}
	if err := problem.Invalid(fields); err != nil {
		return model.Broadcast{}, err
	}
	now := s.Clock.Now()
	b := model.Broadcast{ID: ids.NewAt(now), Title: in.Title, Body: in.Body, Link: in.Link, SenderID: sender, CreatedAt: now}
	rec := s.Store.Record(ctx, "notifications.broadcast.send", b.ARN().String())
	created := docstore.Event{Type: EventCreated, Subject: b.ID, Data: Data{BroadcastID: b.ID, Title: b.Title, Body: b.Body, Link: b.Link}}
	err := s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		_, err := s.Store.Broadcasts.InsertOne(ctx, b)
		return docstore.Effects{Events: []docstore.Event{created}, Audit: []audit.Record{rec}}, err
	})
	return b, err
}

// List returns a page of broadcasts, newest first.
func (s *Service) List(ctx context.Context, before string, limit int) ([]model.Broadcast, error) {
	return mongox.PageDesc[model.Broadcast](ctx, s.Store.Broadcasts, bson.D{}, before, limit)
}
