// Package testenv builds a devices environment on a test MongoDB with fake authz keys, a fake inventory and a fake Moonraker server.
package testenv

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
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
	// Authz decides on the stock; New lets everyone adjust it.
	Authz *testkit.Authz
	Clock *testkit.Clock
	testkit.Outbox
}

// Service is the context of the background jobs and event handlers.
func Service() context.Context { return principal.ServiceContext(context.Background(), store.Service) }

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
	clock := testkit.NewClock(time.Date(2026, 10, 7, 10, 0, 0, 0, time.UTC))
	keys, inv := NewKeys(), NewInventory()
	authz := testkit.NewAuthz()
	authz.Grant("*", stock.PermAdjust, authzclient.Scope{All: true})
	poster := &stock.Poster{Inventory: inv, Authz: authz, DB: db}
	devs := &device.Service{Store: st, Keys: keys, Keyring: cryptox.NewKeyring(db, kek), OfflineAfter: OfflineAfter,
		Log: testkit.Logger(), Clock: clock.Now}
	mr := moonraker.New(time.Second, true)
	mr.Backoff = time.Millisecond
	return &Env{
		Store: st, Keys: keys, Inventory: inv, Authz: authz, Clock: clock, Outbox: testkit.Outbox{DB: db}, Devices: devs,
		Jobs: &job.Service{Store: st, Poster: poster, AckTimeout: time.Minute, MaxAttempts: 2,
			RunTimeout: time.Hour, OfflineAfter: OfflineAfter, Clock: clock.Now},
		Prints: &printing.Service{Store: st, Devices: devs, Moonraker: mr, Poster: poster, Log: testkit.Logger(), Clock: clock.Now},
	}
}

// Register creates a device of kind in site.
func (e *Env) Register(t testing.TB, kind, site string) model.Device {
	t.Helper()
	d, key, err := e.Devices.Register(testkit.As(Manager), device.Input{Kind: kind, Name: kind + " " + site, SiteID: site})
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
	d, found, err := mongox.Get[model.Device](context.Background(), e.Store.Devices, mongox.ByID(id))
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

// Down cuts the connection to MongoDB.
func (e *Env) Down(t testing.TB) {
	t.Helper()
	if err := e.Store.Client.Disconnect(context.Background()); err != nil {
		t.Fatal(err)
	}
}
