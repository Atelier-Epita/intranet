// Package testenv builds a projects environment on a test MongoDB with fake authz (project roles)
// and inventory.
package testenv

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/projects/internal/preset"
	"github.com/Atelier-Epita/intranet/services/projects/internal/production"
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
	testkit.Outbox
	Store      *store.Store
	Projects   *project.Service
	Work       *work.Service
	Presets    *preset.Service
	Production *production.Service
	Importer   *production.Importer
	Roles      *Roles
	Inventory  *Inventory
	Sales      *Sales
	Clock      *testkit.Clock
}

// New starts MongoDB (skipped with -short) and wires the services.
func New(t testing.TB) *Env {
	t.Helper()
	client, db := mongotest.Start(t)
	st := store.New(client, db)
	if err := st.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	clock := testkit.NewClock(time.Date(2026, 10, 7, 10, 0, 0, 0, time.UTC))
	roles, inv, log := newRoles(), &Inventory{}, testkit.Logger()
	env := &Env{
		Outbox: testkit.Outbox{DB: db}, Store: st, Roles: roles, Inventory: inv, Clock: clock,
		Projects: &project.Service{Store: st, Roles: roles, PurgeDelay: PurgeDelay, Log: log, Clock: clock.Now},
		Work:     &work.Service{Store: st, Inventory: inv, Log: log, Clock: clock.Now},
		Presets:  &preset.Service{Store: st, Clock: clock.Now},
		Sales:    &Sales{Plans: map[string]production.Plan{}, Collections: map[string][]any{}, PageSize: 2},
	}
	env.Production = &production.Service{Store: st, Sales: env.Sales, Needs: env.Work, PublicURL: "https://atelier.test/", Log: log, Clock: clock.Now}
	env.Importer = &production.Importer{Production: env.Production, Sales: env.Sales, Projects: env.Projects}
	return env
}

// Service returns a context carrying the projects service principal.
func Service() context.Context { return principal.ServiceContext(context.Background(), store.Service) }

// Create creates a project in site paris owned by user.
func (e *Env) Create(t testing.TB, user, name string, tags ...string) project.Project {
	t.Helper()
	ctx := testkit.As(user)
	p, err := e.Projects.Prepare(ctx, project.Input{Name: name, SiteID: "paris", Tags: tags})
	if err == nil {
		p, err = e.Projects.Create(ctx, p)
	}
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// Reload returns the current state of a project.
func (e *Env) Reload(t testing.TB, id string) project.Project {
	t.Helper()
	p, found, err := mongox.Get[project.Project](context.Background(), e.Store.Projects, mongox.ByID(id))
	if err != nil || !found {
		t.Fatalf("reload %s: %v %v", id, found, err)
	}
	return p
}
