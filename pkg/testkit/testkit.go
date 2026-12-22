// Package testkit holds the fakes and helpers shared by the service tests.
package testkit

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
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

// Clock is a settable time source; pass its Now method to the services.
type Clock struct {
	mu sync.Mutex
	t  time.Time
}

// NewClock returns a clock stopped at t.
func NewClock(t time.Time) *Clock { return &Clock{t: t} }

// Now returns the clock time.
func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

// Set moves the clock to t.
func (c *Clock) Set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = t
}

// Advance moves the clock forward.
func (c *Clock) Advance(d time.Duration) { c.Set(c.Now().Add(d)) }

// Logger discards logs.
func Logger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// As returns a context carrying a signed-in user and the token "token-<user ID>".
func As(userID string) context.Context {
	return with(context.Background(), principal.Principal{ID: userID, Kind: principal.KindUser, RequestID: "req-1"})
}

func with(ctx context.Context, p principal.Principal) context.Context {
	ctx = principal.WithContext(ctx, p)
	if !p.Authenticated() {
		return ctx
	}
	return principal.WithToken(ctx, "token-"+p.ID)
}

// Outbox reads the messages a service enqueued; embed it in the test environment.
type Outbox struct{ DB *mongo.Database }

// Raw returns the payloads enqueued on topic, or on every topic when it is empty (to check that
// no personal data leaks).
func (o Outbox) Raw(t testing.TB, topic string) [][]byte {
	t.Helper()
	filter := bson.D{}
	if topic != "" {
		filter = bson.D{{Key: "topic", Value: topic}}
	}
	msgs, err := mongox.Find[outbox.Message](context.Background(), o.DB.Collection(outbox.Collection), filter)
	if err != nil {
		t.Fatal(err)
	}
	out := make([][]byte, len(msgs))
	for i, m := range msgs {
		out[i] = m.Value
	}
	return out
}

// Audits returns the audit records enqueued with the given action.
func (o Outbox) Audits(t testing.TB, action string) []audit.Record {
	t.Helper()
	return decode(t, o.Raw(t, audit.Topic), func(r audit.Record) bool { return r.Action == action })
}

// Published returns the domain events enqueued on topic with the given type.
func (o Outbox) Published(t testing.TB, topic, typ string) []cloudevent.Event {
	t.Helper()
	return decode(t, o.Raw(t, topic), func(e cloudevent.Event) bool { return e.Type == typ })
}

func decode[T any](t testing.TB, raw [][]byte, keep func(T) bool) []T {
	t.Helper()
	var out []T
	for _, b := range raw {
		var v T
		if err := json.Unmarshal(b, &v); err != nil {
			t.Fatal(err)
		}
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}
