// Package testenv builds a sales environment on a test MongoDB with a fake authorizer.
package testenv

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// Test users (Keycloak IDs).
const (
	Seller   = "00000000-0000-4000-8000-0000000000a1"
	Reader   = "00000000-0000-4000-8000-0000000000b2"
	Stranger = "00000000-0000-4000-8000-0000000000c3"
)

// PurgeDelay is the purge delay of the environment.
const PurgeDelay = 24 * time.Hour

// Env groups the services wired on a fresh database.
type Env struct {
	Store   *store.Store
	Catalog *catalog.Service
	Clock   *Clock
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

// New starts MongoDB (skipped with -short) and wires the services.
func New(t testing.TB) *Env {
	t.Helper()
	client, db := mongotest.Start(t)
	st := store.New(client, db)
	if err := st.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	clock := &Clock{T: time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)}
	return &Env{Store: st, Clock: clock, Catalog: &catalog.Service{Store: st, PurgeDelay: PurgeDelay, Now: clock.Now}}
}

// As returns ctx carrying a user principal.
func As(userID string) context.Context {
	return principal.WithContext(context.Background(), principal.Principal{ID: userID, Kind: principal.KindUser, RequestID: "req-1"})
}

// Authz is a fake authorizer granting permissions per user ("*" for everyone).
type Authz struct {
	mu     sync.Mutex
	grants map[string]map[string]bool
	// Fail makes every call fail with a dependency error.
	Fail bool
	// Targets records the checked targets.
	Targets []string
}

// NewAuthz returns a fake with no grants.
func NewAuthz() *Authz { return &Authz{grants: map[string]map[string]bool{}} }

// Grant gives perms to user.
func (a *Authz) Grant(user string, perms ...string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.grants[user] == nil {
		a.grants[user] = map[string]bool{}
	}
	for _, p := range perms {
		a.grants[user][p] = true
	}
}

// Check implements api.Authorizer.
func (a *Authz) Check(ctx context.Context, perm string, target arn.ARN, _ ...arn.ARN) error {
	p := principal.FromContext(ctx)
	a.mu.Lock()
	defer a.mu.Unlock()
	a.Targets = append(a.Targets, target.String())
	switch {
	case a.Fail:
		return problem.Unavailable("authorization service unavailable")
	case !p.Authenticated():
		return problem.Unauthorized("authentication required")
	case a.grants[p.ID][perm] || a.grants["*"][perm]:
		return nil
	}
	return problem.Forbidden("permission denied")
}
