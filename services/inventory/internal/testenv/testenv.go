// Package testenv wires the inventory services on a test MongoDB with a fake authorizer.
package testenv

import (
	"context"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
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

// Add moves the clock forward.
func (c *Clock) Add(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.T = c.T.Add(d)
}

// Check is a recorded authorization check.
type Check struct {
	Perm    string
	Target  string
	Parents []string
}

// Authz is a fake authorizer: Allow grants a permission everywhere (or on the listed targets
// when Targets holds the permission, never under a parent of DenyParents), Scopes answers
// lookups (default: everything when allowed).
type Authz struct {
	mu          sync.Mutex
	Allow       map[string]bool
	Targets     map[string][]string
	DenyParents map[string]bool
	Scopes      map[string]authzclient.Scope
	Fail        error
	Checks      []Check
}

// NewAuthz returns a fake allowing perms.
func NewAuthz(perms ...string) *Authz {
	a := &Authz{Allow: map[string]bool{}, Targets: map[string][]string{}, DenyParents: map[string]bool{},
		Scopes: map[string]authzclient.Scope{}}
	for _, p := range perms {
		a.Allow[p] = true
	}
	return a
}

// Check implements api.Authorizer.
func (a *Authz) Check(_ context.Context, perm string, target arn.ARN, parents ...arn.ARN) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	c := Check{Perm: perm, Target: target.String()}
	denied := false
	for _, p := range parents {
		c.Parents = append(c.Parents, p.String())
		denied = denied || a.DenyParents[p.String()]
	}
	a.Checks = append(a.Checks, c)
	if a.Fail != nil {
		return a.Fail
	}
	if !a.Allow[perm] || denied {
		return problem.Forbidden("permission denied")
	}
	if ts, ok := a.Targets[perm]; ok {
		for _, t := range ts {
			if t == c.Target {
				return nil
			}
		}
		return problem.Forbidden("permission denied")
	}
	return nil
}

// Lookup implements api.Authorizer.
func (a *Authz) Lookup(_ context.Context, perm string) (authzclient.Scope, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.Fail != nil {
		return authzclient.Scope{}, a.Fail
	}
	if s, ok := a.Scopes[perm]; ok {
		return s, nil
	}
	return authzclient.Scope{All: a.Allow[perm]}, nil
}

// Set replaces the allowed permissions.
func (a *Authz) Set(perms ...string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.Allow = map[string]bool{}
	for _, p := range perms {
		a.Allow[p] = true
	}
}

// Last returns the last recorded check.
func (a *Authz) Last() Check {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.Checks) == 0 {
		return Check{}
	}
	return a.Checks[len(a.Checks)-1]
}

// Env groups the services wired on a fresh database.
type Env struct {
	Store       *store.Store
	Items       *item.Service
	Locations   *location.Service
	Sites       *sites.Service
	Maintenance *maintenance.Service
	Issues      *issue.Service
	History     *history.Service
	Clock       *Clock
}

// Logger discards logs.
func Logger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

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
	clock := &Clock{T: time.Date(2026, 10, 6, 12, 0, 0, 0, time.UTC)}
	e := &Env{Store: st, Clock: clock}
	e.Locations = &location.Service{Store: st, Now: clock.Now}
	if err := e.Locations.Seed(ctx, []string{"paris", "strasbourg"}); err != nil {
		t.Fatal(err)
	}
	e.Sites = &sites.Service{Store: st}
	e.Items = &item.Service{Store: st, Locations: e.Locations, Alerts: e.Sites, PurgeDelay: 24 * time.Hour,
		PublicURL: "https://atelier.test/", Log: Logger(), Now: clock.Now}
	e.Maintenance = &maintenance.Service{Store: st, Items: e.Items, Now: clock.Now}
	e.Issues = &issue.Service{Store: st, Items: e.Items, Now: clock.Now}
	e.History = &history.Service{Store: st}
	return e
}

// As returns a context carrying a user principal.
func As(userID string) context.Context {
	return principal.WithContext(context.Background(), principal.Principal{ID: userID, Kind: principal.KindUser})
}

// Admin returns a context carrying a user principal in admin mode.
func Admin(userID string) context.Context {
	return principal.WithContext(context.Background(),
		principal.Principal{ID: userID, Kind: principal.KindUser, AdminMode: true})
}

// Ctx returns a context for the default user.
func Ctx() context.Context { return As(User) }
