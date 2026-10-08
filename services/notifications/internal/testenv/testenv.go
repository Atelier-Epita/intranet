// Package testenv builds a notifications environment on a test MongoDB.
package testenv

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/broadcasts"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/dispatch"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/inbox"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/prefs"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/store"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/webhooks"
)

// Test users (Keycloak IDs).
const (
	Alice = "00000000-0000-4000-8000-0000000000a1"
	Bob   = "00000000-0000-4000-8000-0000000000b2"
	Carol = "00000000-0000-4000-8000-0000000000c3"
)

// testKEK is a base64 32-byte key for tests only.
const testKEK = "dGVzdC1vbmx5LWtleS1lbmNyeXB0aW9uLWtleS0zMmI="

// Clock is a settable time source.
type Clock struct {
	mu sync.Mutex
	T  time.Time
}

// Now returns the clock time.
func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.T
}

// Advance moves the clock forward.
func (c *Clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.T = c.T.Add(d)
}

// Logger discards logs.
func Logger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// Env groups the services wired on a fresh database.
type Env struct {
	Store      *store.Store
	Keys       *cryptox.Keyring
	Clock      *Clock
	Prefs      *prefs.Service
	Dispatcher *dispatch.Dispatcher
	Webhooks   *webhooks.Service
	Inbox      *inbox.Service
	Broadcasts *broadcasts.Service
}

// New starts MongoDB (skipped with -short) and wires the services.
func New(t testing.TB) *Env {
	t.Helper()
	client, db := mongotest.Start(t)
	st := store.New(client, db)
	if err := st.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	kek, err := cryptox.NewAESKEKFromBase64(testKEK)
	if err != nil {
		t.Fatal(err)
	}
	clock := &Clock{T: time.Date(2026, 10, 7, 10, 0, 0, 0, time.UTC)}
	keys := cryptox.NewKeyring(db, kek)
	p := &prefs.Service{Store: st, Now: clock.Now}
	return &Env{
		Store: st, Keys: keys, Clock: clock, Prefs: p,
		Dispatcher: &dispatch.Dispatcher{Store: st, Prefs: p, Now: clock.Now},
		Webhooks:   &webhooks.Service{Store: st, Keys: keys, Now: clock.Now, AllowHTTP: true},
		Inbox:      &inbox.Service{Store: st, Now: clock.Now},
		Broadcasts: &broadcasts.Service{Store: st, Now: clock.Now},
	}
}

// As returns ctx carrying a user principal.
func As(userID string) context.Context {
	return principal.WithContext(context.Background(), principal.Principal{ID: userID, Kind: principal.KindUser, RequestID: "req-1"})
}

// Service returns ctx carrying the notifications service principal.
func Service() context.Context {
	return principal.WithContext(context.Background(), principal.Principal{ID: "notifications", Kind: principal.KindService})
}

func (e *Env) values(t testing.TB, topic string) [][]byte {
	t.Helper()
	cur, err := e.Store.DB.Collection(outbox.Collection).Find(context.Background(), bson.D{{Key: "topic", Value: topic}})
	if err != nil {
		t.Fatal(err)
	}
	var msgs []outbox.Message
	if err := cur.All(context.Background(), &msgs); err != nil {
		t.Fatal(err)
	}
	out := make([][]byte, len(msgs))
	for i, m := range msgs {
		out[i] = m.Value
	}
	return out
}

// Audits returns the audit records enqueued with the given action.
func (e *Env) Audits(t testing.TB, action string) []audit.Record {
	t.Helper()
	var out []audit.Record
	for _, v := range e.values(t, audit.Topic) {
		var r audit.Record
		if err := json.Unmarshal(v, &r); err != nil {
			t.Fatal(err)
		}
		if r.Action == action {
			out = append(out, r)
		}
	}
	return out
}

// Published returns the CloudEvents enqueued on topic with the given type.
func (e *Env) Published(t testing.TB, topic, typ string) []cloudevent.Event {
	t.Helper()
	var out []cloudevent.Event
	for _, v := range e.values(t, topic) {
		var ev cloudevent.Event
		if err := json.Unmarshal(v, &ev); err != nil {
			t.Fatal(err)
		}
		if ev.Type == typ {
			out = append(out, ev)
		}
	}
	return out
}

// Count returns the number of documents of a collection matching filter.
func Count(t testing.TB, c *mongo.Collection, filter bson.D) int64 {
	t.Helper()
	n, err := c.CountDocuments(context.Background(), filter)
	if err != nil {
		t.Fatal(err)
	}
	return n
}
