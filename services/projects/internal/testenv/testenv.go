// Package testenv builds a projects environment on a test MongoDB with fake authz (decisions and
// project roles) and inventory.
package testenv

import (
	"context"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
	"github.com/Atelier-Epita/intranet/services/projects/internal/work"
)

// Test users (Keycloak IDs).
const (
	Owner    = "00000000-0000-4000-8000-0000000000a1"
	Member   = "00000000-0000-4000-8000-0000000000b2"
	Stranger = "00000000-0000-4000-8000-0000000000c3"
)

// PurgeDelay is the purge delay of the environment.
const PurgeDelay = 24 * time.Hour

// Env groups the services wired on a fresh database.
type Env struct {
	Store     *store.Store
	Projects  *project.Service
	Work      *work.Service
	Roles     *Roles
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
	clock := &Clock{T: time.Date(2026, 10, 7, 10, 0, 0, 0, time.UTC)}
	roles, inv := NewRoles(), &Inventory{}
	return &Env{
		Store: st, Roles: roles, Inventory: inv, Clock: clock,
		Projects: &project.Service{Store: st, Roles: roles, PurgeDelay: PurgeDelay, Log: Logger(), Now: clock.Now},
		Work:     &work.Service{Store: st, Inventory: inv, Log: Logger(), Now: clock.Now},
	}
}

// As returns ctx carrying a user principal and a forwarded token.
func As(userID string) context.Context {
	ctx := principal.WithContext(context.Background(), principal.Principal{ID: userID, Kind: principal.KindUser, RequestID: "req-1"})
	return principal.WithToken(ctx, "token-"+userID)
}

// Service returns ctx carrying the projects service principal.
func Service() context.Context {
	return principal.WithContext(context.Background(), principal.Principal{ID: "projects", Kind: principal.KindService})
}

// Create creates a project in site paris owned by user.
func (e *Env) Create(t testing.TB, user, name string, tags ...string) project.Project {
	t.Helper()
	ctx := As(user)
	p, err := e.Projects.Prepare(ctx, project.Input{Name: name, SiteID: "paris", Tags: tags})
	if err != nil {
		t.Fatal(err)
	}
	if p, err = e.Projects.Create(ctx, p); err != nil {
		t.Fatal(err)
	}
	return p
}

// Reload returns the current state of a project.
func (e *Env) Reload(t testing.TB, id string) project.Project {
	t.Helper()
	p, found, err := store.Get[project.Project](context.Background(), e.Store.Projects, store.ByID(id))
	if err != nil || !found {
		t.Fatalf("reload %s: %v %v", id, found, err)
	}
	return p
}
