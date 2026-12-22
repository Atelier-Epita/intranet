// Package testenv builds an events environment on a test MongoDB.
package testenv

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
	"github.com/Atelier-Epita/intranet/services/events/internal/store"
	"github.com/Atelier-Epita/intranet/services/events/internal/token"
)

// Env groups the services wired on a fresh database.
type Env struct {
	testkit.Outbox
	Store  *store.Store
	Events *event.Service
	Tokens *token.Service
	Clock  *testkit.Clock
}

// New starts MongoDB (skipped with -short) and wires the services.
func New(t testing.TB) *Env {
	t.Helper()
	client, db := mongotest.Start(t)
	st := store.New(client, db)
	if err := st.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	clock := testkit.NewClock(time.Date(2026, 10, 6, 10, 0, 0, 0, time.UTC))
	return &Env{
		Outbox: testkit.Outbox{DB: db}, Store: st, Clock: clock,
		Events: &event.Service{Store: st, DefaultTZ: "Europe/Paris", PurgeDelay: 24 * time.Hour, Clock: clock.Now},
		Tokens: &token.Service{Store: st, PublicURL: "https://api.test", Clock: clock.Now},
	}
}

// Create saves an event created by user.
func (e *Env) Create(t testing.TB, user string, d event.Details) event.Event {
	t.Helper()
	ctx := testkit.As(user)
	ev, err := e.Events.Prepare(ctx, d)
	if err == nil {
		ev, err = e.Events.Create(ctx, ev)
	}
	if err != nil {
		t.Fatal(err)
	}
	return ev
}
