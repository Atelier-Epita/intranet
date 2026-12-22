// Package testenv wires the discord services on a test MongoDB with a fake Discord, a fake authz
// and a fake public events API.
package testenv

import (
	"context"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/eventsync"
	"github.com/Atelier-Epita/intranet/services/discord/internal/guilds"
	"github.com/Atelier-Epita/intranet/services/discord/internal/links"
	"github.com/Atelier-Epita/intranet/services/discord/internal/rolesync"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
)

// Env groups the services wired on a fresh database.
type Env struct {
	testkit.Outbox
	Store   *store.Store
	Discord *discordapi.Fake
	Authz   *Authz
	Source  *Source
	Clock   *testkit.Clock
	Guilds  *guilds.Service
	Roles   *rolesync.Syncer
	Events  *eventsync.Syncer
	Links   *links.Service
}

// New starts MongoDB (skipped with -short) and wires the services.
func New(t testing.TB) *Env {
	t.Helper()
	client, db := mongotest.Start(t)
	st := store.New(client, db)
	if err := st.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	clock := testkit.NewClock(time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC))
	fake, src := discordapi.NewFake(), &Source{Events: map[string]eventsync.PublicEvent{}}
	az := &Authz{Authz: testkit.NewAuthz(), roles: map[string][]string{}}
	roles := &rolesync.Syncer{Store: st, API: fake, Roles: az, Clock: clock.Now}
	events := &eventsync.Syncer{Store: st, API: fake, Source: src, PublicURL: "https://atelier.test", Window: 15 * 24 * time.Hour,
		Clock: clock.Now}
	return &Env{
		Outbox: testkit.Outbox{DB: db}, Store: st, Discord: fake, Authz: az, Source: src, Clock: clock, Roles: roles, Events: events,
		Guilds: &guilds.Service{Store: st, API: fake, Roles: roles, Events: events, Clock: clock.Now},
		Links: &links.Service{Store: st, API: fake, Roles: roles, ClientID: "42", RedirectURL: "https://atelier.test/app/profile/discord/callback",
			Clock: clock.Now},
	}
}

// Service returns ctx carrying the discord service principal.
func Service() context.Context { return principal.ServiceContext(context.Background(), store.Service) }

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

// Authz adds to the shared fake the global roles of users and the step-up that
// discord.guild.authorize requires (users in admin mode have one).
type Authz struct {
	*testkit.Authz
	mu    sync.Mutex
	roles map[string][]string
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

// Check implements authzclient.Authorizer.
func (a *Authz) Check(ctx context.Context, perm string, target arn.ARN, parents ...arn.ARN) error {
	err := a.Authz.Check(ctx, perm, target, parents...)
	if err == nil && perm == "discord.guild.authorize" && !principal.FromContext(ctx).AdminMode {
		return problem.Forbidden("a recent passkey validation is required").WithCode("step_up_required")
	}
	return err
}
