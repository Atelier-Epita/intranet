// Package testenv builds a bank-sync environment on a test MongoDB with the mock provider, a
// scriptable fake provider and a fake authorizer.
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

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/bank"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider/mock"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/store"
)

// Test users (Keycloak IDs).
const (
	Treasurer = "00000000-0000-4000-8000-0000000000a1"
	Reader    = "00000000-0000-4000-8000-0000000000b2"
	Stranger  = "00000000-0000-4000-8000-0000000000c3"
)

// testKEK is a base64 32-byte key for tests only.
const testKEK = "dGVzdC1vbmx5LWtleS1lbmNyeXB0aW9uLWtleS0zMmI="

// Env groups the services wired on a fresh database.
type Env struct {
	Store *store.Store
	Bank  *bank.Service
	Keys  *cryptox.Keyring
	Fake  *Fake
	Clock *Clock
}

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

// Settings are the synchronisation settings of the environment.
var Settings = bank.Settings{
	RedirectURL: "http://localhost:3000/finance/bank/callback", ConsentDuration: 90 * 24 * time.Hour,
	Lookback: 30 * 24 * time.Hour, Overlap: 3 * 24 * time.Hour, ExpiringNotice: 7 * 24 * time.Hour, StateTTL: time.Hour,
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
	m := mock.New()
	m.Now = clock.Now
	fake := NewFake()
	keys := cryptox.NewKeyring(db, kek)
	return &Env{
		Store: st, Keys: keys, Fake: fake, Clock: clock,
		Bank: &bank.Service{Store: st, Keys: keys, Providers: provider.NewRegistry(m, fake), Settings: Settings,
			Log: Logger(), Now: clock.Now},
	}
}

// As returns ctx carrying a user principal and a forwarded token.
func As(userID string) context.Context {
	ctx := principal.WithContext(context.Background(), principal.Principal{ID: userID, Kind: principal.KindUser, RequestID: "req-1"})
	return principal.WithToken(ctx, "token-"+userID)
}

// Service returns ctx carrying the bank-sync service principal.
func Service() context.Context {
	return principal.WithContext(context.Background(), principal.Principal{ID: "bank-sync", Kind: principal.KindService})
}

// Connect creates an active mock connection in site.
func (e *Env) Connect(t testing.TB, site string) bank.Connection {
	t.Helper()
	c, err := e.Bank.Create(As(Treasurer), bank.Input{SiteID: site, Provider: mock.Name, Name: "Banque " + site})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Reload returns the stored connection.
func (e *Env) Reload(t testing.TB, id string) bank.Connection {
	t.Helper()
	c, found, err := store.Get[bank.Connection](context.Background(), e.Store.Connections, store.ByID(id))
	if err != nil || !found {
		t.Fatalf("reload %s: %v %v", id, found, err)
	}
	return c
}

// Never is a validator no document satisfies: Reject(t, coll, Never) fails every write to coll.
var Never = bson.D{{Key: "$expr", Value: false}}

// Reject makes the writes to an existing collection that do not satisfy validator fail.
func (e *Env) Reject(t testing.TB, collection string, validator bson.D) {
	t.Helper()
	cmd := bson.D{{Key: "collMod", Value: collection}, {Key: "validator", Value: validator}, {Key: "validationAction", Value: "error"}}
	if err := e.Store.DB.RunCommand(context.Background(), cmd).Err(); err != nil {
		t.Fatal(err)
	}
}

// RejectTopic makes the outbox refuse the messages of topic.
func (e *Env) RejectTopic(t testing.TB, topic string) {
	t.Helper()
	e.Reject(t, outbox.Collection, bson.D{{Key: "topic", Value: bson.D{{Key: "$ne", Value: topic}}}})
}

func (e *Env) values(t testing.TB, topic string) [][]byte {
	t.Helper()
	filter := bson.D{}
	if topic != "" {
		filter = bson.D{{Key: "topic", Value: topic}}
	}
	cur, err := e.Store.DB.Collection(outbox.Collection).Find(context.Background(), filter)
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

// RawOutbox returns every outbox payload (to check that no secret leaks).
func (e *Env) RawOutbox(t testing.TB) [][]byte {
	t.Helper()
	return e.values(t, "")
}
