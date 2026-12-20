// Package testenv wires the discord services on a test MongoDB with a fake Discord, a fake authz
// and a fake public events API.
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
	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/eventsync"
	"github.com/Atelier-Epita/intranet/services/discord/internal/guilds"
	"github.com/Atelier-Epita/intranet/services/discord/internal/links"
	"github.com/Atelier-Epita/intranet/services/discord/internal/rolesync"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
)

// Env groups the services wired on a fresh database.
type Env struct {
	Store   *store.Store
	Discord *discordapi.Fake
	Authz   *Authz
	Source  *Source
	Clock   *Clock
	Guilds  *guilds.Service
	Roles   *rolesync.Syncer
	Events  *eventsync.Syncer
	Links   *links.Service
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
	clock := &Clock{T: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
	fake, az, src := discordapi.NewFake(), NewAuthz(), &Source{Events: map[string]eventsync.PublicEvent{}}
	roles := &rolesync.Syncer{Store: st, API: fake, Roles: az, Log: Logger(), Now: clock.Now}
	events := &eventsync.Syncer{Store: st, API: fake, Source: src, PublicURL: "https://atelier.test", Window: 15 * 24 * time.Hour,
		Log: Logger(), Now: clock.Now}
	return &Env{
		Store: st, Discord: fake, Authz: az, Source: src, Clock: clock, Roles: roles, Events: events,
		Guilds: &guilds.Service{Store: st, API: fake, Roles: roles, Events: events, Log: Logger(), Now: clock.Now},
		Links: &links.Service{Store: st, API: fake, Roles: roles, ClientID: "42", RedirectURL: "https://atelier.test/app/profile/discord/callback",
			Now: clock.Now},
	}
}

// As returns ctx carrying a user principal.
func As(userID string) context.Context {
	return principal.WithContext(context.Background(), principal.Principal{ID: userID, Kind: principal.KindUser})
}

// Service returns ctx carrying the discord service principal.
func Service() context.Context { return store.ServiceContext(context.Background()) }

// Source is a fake public events API.
type Source struct {
	mu     sync.Mutex
	Events map[string]eventsync.PublicEvent
	Fail   bool
}

// Put sets a public event (nil Next for a finished one).
func (s *Source) Put(e eventsync.PublicEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Events[e.ID] = e
}

// Delete makes an event private or deleted.
func (s *Source) Delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.Events, id)
}

// Event implements eventsync.Source.
func (s *Source) Event(_ context.Context, id string) (eventsync.PublicEvent, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Fail {
		return eventsync.PublicEvent{}, false, problem.Unavailable("events unavailable")
	}
	e, ok := s.Events[id]
	return e, ok, nil
}

// Upcoming implements eventsync.Source.
func (s *Source) Upcoming(_ context.Context, from, to time.Time) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Fail {
		return nil, problem.Unavailable("events unavailable")
	}
	var out []string
	for id, e := range s.Events {
		if e.Next != nil && e.Next.EndsAt.After(from) && e.Next.StartsAt.Before(to) {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out, nil
}

// Authz is a fake authorizer: grants per user and permission, roles per user.
type Authz struct {
	mu     sync.Mutex
	grants map[string]map[string]authzclient.Scope
	roles  map[string][]string
	// StepUp lists the users with a fresh step-up.
	StepUp map[string]bool
	// Fail makes every call fail with a dependency error.
	Fail bool
}

// NewAuthz returns a fake with no grants; every user holds the "DEF" role.
func NewAuthz() *Authz {
	return &Authz{grants: map[string]map[string]authzclient.Scope{}, roles: map[string][]string{}, StepUp: map[string]bool{}}
}

// Grant gives perm on scope to user.
func (a *Authz) Grant(user, perm string, s authzclient.Scope) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.grants[user] == nil {
		a.grants[user] = map[string]authzclient.Scope{}
	}
	a.grants[user][perm] = s
}

// SetRoles sets the global roles of a user (the default role "DEF" is always added).
func (a *Authz) SetRoles(user string, roles ...string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.roles[user] = roles
}

// UserRoles implements rolesync.RoleSource.
func (a *Authz) UserRoles(_ context.Context, ids []string) (map[string][]string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.Fail {
		return nil, problem.Unavailable("authorization service unavailable")
	}
	out := map[string][]string{}
	for _, id := range ids {
		out[id] = append([]string{"DEF"}, a.roles[id]...)
	}
	return out, nil
}

// Check implements api.Authorizer (discord.guild.authorize is sensitive).
func (a *Authz) Check(ctx context.Context, perm string, target arn.ARN, _ ...arn.ARN) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	p := principal.FromContext(ctx)
	switch {
	case a.Fail:
		return problem.Unavailable("authorization service unavailable")
	case !p.Authenticated():
		return problem.Unauthorized("authentication required")
	}
	s, ok := a.grants[p.ID][perm]
	if !ok || !s.All && !slices.Contains(s.IDs, target.Leaf().ID) {
		return problem.Forbidden("permission denied")
	}
	if perm == "discord.guild.authorize" && !a.StepUp[p.ID] {
		return problem.Forbidden("a recent passkey validation is required").WithCode("step_up_required")
	}
	return nil
}

// Lookup implements api.Authorizer.
func (a *Authz) Lookup(ctx context.Context, perm string) (authzclient.Scope, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.Fail {
		return authzclient.Scope{}, problem.Unavailable("authorization service unavailable")
	}
	return a.grants[principal.FromContext(ctx).ID][perm], nil
}
