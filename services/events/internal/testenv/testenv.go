// Package testenv builds an events environment on a test MongoDB, with a fake authz.
package testenv

import (
	"context"
	"io"
	"log/slog"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
	"github.com/Atelier-Epita/intranet/services/events/internal/store"
	"github.com/Atelier-Epita/intranet/services/events/internal/token"
)

// Env groups the services wired on a fresh database.
type Env struct {
	Store  *store.Store
	Events *event.Service
	Tokens *token.Service
	Clock  *Clock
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

// Set moves the clock.
func (c *Clock) Set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.T = t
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
	clock := &Clock{T: time.Date(2026, 10, 6, 10, 0, 0, 0, time.UTC)}
	return &Env{
		Store:  st,
		Events: &event.Service{Store: st, DefaultTZ: "Europe/Paris", PurgeDelay: 24 * time.Hour, Now: clock.Now},
		Tokens: &token.Service{Store: st, PublicURL: "https://api.test", Now: clock.Now},
		Clock:  clock,
	}
}

// As returns ctx carrying a user principal.
func As(userID string) context.Context {
	return principal.WithContext(context.Background(), principal.Principal{ID: userID, Kind: principal.KindUser})
}

// Authz is a fake authorizer granting scopes per user and permission.
type Authz struct {
	mu     sync.Mutex
	grants map[string]map[string]authzclient.Scope
	roles  map[string]authzclient.Roles
	// RoleCalls counts Roles calls.
	RoleCalls int
	// Fail makes every call fail with a dependency error.
	Fail bool
}

// NewAuthz returns a fake with no grants.
func NewAuthz() *Authz {
	return &Authz{grants: map[string]map[string]authzclient.Scope{}, roles: map[string]authzclient.Roles{}}
}

// SetRoles sets the roles of a principal ID.
func (a *Authz) SetRoles(id string, r authzclient.Roles) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.roles[id] = r
}

// Roles implements api.Authorizer.
func (a *Authz) Roles(ctx context.Context) (authzclient.Roles, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.RoleCalls++
	if a.Fail {
		return authzclient.Roles{}, problem.Unavailable("authorization service unavailable")
	}
	return a.roles[principal.FromContext(ctx).ID], nil
}

// Grant gives perm on scope to user ("*" for everyone).
func (a *Authz) Grant(user, perm string, scope authzclient.Scope) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.grants[user] == nil {
		a.grants[user] = map[string]authzclient.Scope{}
	}
	a.grants[user][perm] = scope
}

func (a *Authz) scope(ctx context.Context, perm string) (authzclient.Scope, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	p := principal.FromContext(ctx)
	if s, ok := a.grants[p.ID][perm]; ok {
		return s, true
	}
	s, ok := a.grants["*"][perm]
	return s, ok
}

func elevated(perm string) bool { return perm == "events.event.manage_all" }

// Check implements api.Authorizer.
func (a *Authz) Check(ctx context.Context, perm string, target arn.ARN, parents ...arn.ARN) error {
	p := principal.FromContext(ctx)
	switch {
	case a.Fail:
		return problem.Unavailable("authorization service unavailable")
	case !p.Authenticated():
		return problem.Unauthorized("authentication required")
	case p.Kind == principal.KindService:
		return nil
	}
	s, ok := a.scope(ctx, perm)
	if !ok || !covers(s, target, parents) {
		return problem.Forbidden("permission denied")
	}
	if elevated(perm) && !p.AdminMode {
		return problem.Forbidden("admin mode is required").WithCode("admin_mode_required")
	}
	return nil
}

func covers(s authzclient.Scope, target arn.ARN, parents []arn.ARN) bool {
	if s.All || slices.Contains(s.Sites, target.Site) || slices.Contains(s.IDs, target.Leaf().ID) {
		return true
	}
	for _, p := range parents {
		if p.Service == "projects" && slices.Contains(s.Projects, p.Leaf().ID) {
			return true
		}
	}
	return false
}

// Lookup implements api.Authorizer.
func (a *Authz) Lookup(ctx context.Context, perm string) (authzclient.Scope, error) {
	if a.Fail {
		return authzclient.Scope{}, problem.Unavailable("authorization service unavailable")
	}
	s, _ := a.scope(ctx, perm)
	if elevated(perm) && !principal.FromContext(ctx).AdminMode {
		return authzclient.Scope{}, nil
	}
	return s, nil
}
