// Package testenv wires the inventory services on a test MongoDB.
package testenv

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/history"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/issue"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/location"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/maintenance"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/sites"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
)

// User is the default test user.
const User = "00000000-0000-4000-8000-000000000002"

// Env groups the services wired on a fresh database.
type Env struct {
	testkit.Outbox
	Store       *store.Store
	Items       *item.Service
	Locations   *location.Service
	Sites       *sites.Service
	Maintenance *maintenance.Service
	Issues      *issue.Service
	History     *history.Service
	Clock       *testkit.Clock
}

// New starts MongoDB (skipped with -short) and wires the services; default node types are
// seeded for "paris" and "strasbourg".
func New(t testing.TB) *Env {
	t.Helper()
	client, db := mongotest.Start(t)
	ctx := context.Background()
	st := store.New(client, db)
	if err := st.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	clock := testkit.NewClock(time.Date(2026, 10, 6, 12, 0, 0, 0, time.UTC))
	e := &Env{Outbox: testkit.Outbox{DB: db}, Store: st, Clock: clock, Sites: &sites.Service{Store: st}, History: &history.Service{Store: st},
		Locations: &location.Service{Store: st, Clock: clock.Now}}
	if err := e.Locations.Seed(ctx, []string{"paris", "strasbourg"}); err != nil {
		t.Fatal(err)
	}
	e.Items = &item.Service{Store: st, Locations: e.Locations, Sites: e.Sites, PurgeDelay: 24 * time.Hour,
		PublicURL: "https://atelier.test/", Log: testkit.Logger(), Clock: clock.Now}
	e.Maintenance = &maintenance.Service{Store: st, Items: e.Items, Clock: clock.Now}
	e.Issues = &issue.Service{Store: st, Items: e.Items, Clock: clock.Now}
	return e
}

// Ctx returns a context for the default user.
func Ctx() context.Context { return testkit.As(User) }

// Events returns the CloudEvents queued on topic, oldest first.
func (e *Env) Events(t testing.TB, topic string) []cloudevent.Event {
	t.Helper()
	raw := e.Raw(t, topic)
	out := make([]cloudevent.Event, len(raw))
	for i, b := range raw {
		if err := json.Unmarshal(b, &out[i]); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// EventTypes returns the types of the events queued on topic.
func (e *Env) EventTypes(t testing.TB, topic string) []string {
	t.Helper()
	var out []string
	for _, ev := range e.Events(t, topic) {
		out = append(out, ev.Type)
	}
	return out
}

// Event builds an event as consumed from another service.
func Event(t testing.TB, typ string, data any) cloudevent.Event {
	t.Helper()
	ev, err := cloudevent.New(context.Background(), "test", typ, "subject", data)
	if err != nil {
		t.Fatal(err)
	}
	return ev
}

// Create prepares and stores an item as the default user.
func (e *Env) Create(in item.Input) (item.Item, error) {
	it, err := e.Items.Prepare(Ctx(), in)
	if err != nil {
		return it, err
	}
	return e.Items.Insert(Ctx(), it)
}
