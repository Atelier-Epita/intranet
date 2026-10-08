// Package testenv builds a devices environment on a test MongoDB with fake authz (keys and
// decisions), a fake inventory and a fake Moonraker server.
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
	"github.com/Atelier-Epita/intranet/services/devices/internal/device"
	"github.com/Atelier-Epita/intranet/services/devices/internal/job"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/moonraker"
	"github.com/Atelier-Epita/intranet/services/devices/internal/printing"
	"github.com/Atelier-Epita/intranet/services/devices/internal/stock"
	"github.com/Atelier-Epita/intranet/services/devices/internal/store"
)

// Test users (Keycloak IDs).
const (
	Manager  = "00000000-0000-4000-8000-0000000000a1"
	Member   = "00000000-0000-4000-8000-0000000000b2"
	Stranger = "00000000-0000-4000-8000-0000000000c3"
)

// testKEK is a base64 32-byte key for tests only.
const testKEK = "dGVzdC1vbmx5LWtleS1lbmNyeXB0aW9uLWtleS0zMmI="

// OfflineAfter is the presence timeout of the environment.
const OfflineAfter = 2 * time.Minute

// Env groups the services wired on a fresh database.
type Env struct {
	Store     *store.Store
	Devices   *device.Service
	Jobs      *job.Service
	Prints    *printing.Service
	Keys      *Keys
	Inventory *Inventory
	Clock     *Clock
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
	keys, inv := NewKeys(), NewInventory()
	poster := &stock.Poster{Inventory: inv}
	devs := &device.Service{Store: st, Keys: keys, Keyring: cryptox.NewKeyring(db, kek), OfflineAfter: OfflineAfter,
		Log: Logger(), Now: clock.Now}
	mr := moonraker.New(time.Second)
	mr.Backoff = time.Millisecond
	return &Env{
		Store: st, Keys: keys, Inventory: inv, Clock: clock, Devices: devs,
		Jobs: &job.Service{Store: st, Poster: poster, Notify: &job.Notifier{}, AckTimeout: time.Minute, MaxAttempts: 2,
			RunTimeout: time.Hour, OfflineAfter: OfflineAfter, Log: Logger(), Now: clock.Now},
		Prints: &printing.Service{Store: st, Devices: devs, Moonraker: mr, Poster: poster, Log: Logger(), Now: clock.Now},
	}
}

// As returns ctx carrying a user principal and a forwarded token.
func As(userID string) context.Context {
	ctx := principal.WithContext(context.Background(), principal.Principal{ID: userID, Kind: principal.KindUser, RequestID: "req-1"})
	return principal.WithToken(ctx, "token-"+userID)
}

// Service returns ctx carrying the devices service principal.
func Service() context.Context {
	return principal.WithContext(context.Background(), principal.Principal{ID: store.Service, Kind: principal.KindService})
}

// Register creates a device of kind in site.
func (e *Env) Register(t testing.TB, kind, site string) model.Device {
	t.Helper()
	d, key, err := e.Devices.Register(As(Manager), device.Input{Kind: kind, Name: kind + " " + site, SiteID: site})
	if err != nil || key == "" {
		t.Fatalf("register: %v", err)
	}
	return d
}

// Online registers a device and records a heartbeat.
func (e *Env) Online(t testing.TB, kind, site string) model.Device {
	t.Helper()
	d, err := e.Devices.Heartbeat(Service(), e.Register(t, kind, site), device.Heartbeat{})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// Reload returns the stored device.
func (e *Env) Reload(t testing.TB, id string) model.Device {
	t.Helper()
	d, found, err := store.Get[model.Device](context.Background(), e.Store.Devices, store.ByID(id))
	if err != nil || !found {
		t.Fatalf("reload %s: %v %v", id, found, err)
	}
	return d
}

// Job returns the stored job.
func (e *Env) Job(t testing.TB, id string) model.Job {
	t.Helper()
	j, err := e.Jobs.Get(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return j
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
