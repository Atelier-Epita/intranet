package testenv_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/discord/internal/eventsync"
	"github.com/Atelier-Epita/intranet/services/discord/internal/model"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
	. "github.com/Atelier-Epita/intranet/services/discord/internal/testenv"
)

func TestClock(t *testing.T) {
	c := &Clock{T: time.Unix(0, 0)}
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	c.Set(at)
	if !c.Now().Equal(at) {
		t.Fatal(c.Now())
	}
	Logger().Info("discarded")
}

func TestPrincipals(t *testing.T) {
	if p := principal.FromContext(As(User1)); p.ID != User1 || p.Kind != principal.KindUser {
		t.Fatalf("user %+v", p)
	}
	if p := principal.FromContext(Service()); p.ID != store.Service || p.Kind != principal.KindService {
		t.Fatalf("service %+v", p)
	}
}

func TestSource(t *testing.T) {
	ctx := context.Background()
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	s := &Source{Events: map[string]eventsync.PublicEvent{}}
	s.Put(eventsync.PublicEvent{ID: "E2", Next: &eventsync.Slot{StartsAt: at.Add(time.Hour), EndsAt: at.Add(2 * time.Hour)}})
	s.Put(eventsync.PublicEvent{ID: "E1", Next: &eventsync.Slot{StartsAt: at, EndsAt: at.Add(time.Hour)}})
	s.Put(eventsync.PublicEvent{ID: "Late", Next: &eventsync.Slot{StartsAt: at.Add(48 * time.Hour), EndsAt: at.Add(49 * time.Hour)}})
	s.Put(eventsync.PublicEvent{ID: "Over"})
	ids, err := s.Upcoming(ctx, at, at.Add(24*time.Hour))
	if err != nil || !slices.Equal(ids, []string{"E1", "E2"}) {
		t.Fatalf("upcoming %v %v", ids, err)
	}
	if e, ok, err := s.Event(ctx, "E1"); !ok || err != nil || e.ID != "E1" {
		t.Fatalf("event %v %v %v", e, ok, err)
	}
	s.Delete("E1")
	if _, ok, err := s.Event(ctx, "E1"); ok || err != nil {
		t.Fatal("deleted event", ok, err)
	}
	s.Fail = true
	if _, _, err := s.Event(ctx, "E2"); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatal(err)
	}
	if _, err := s.Upcoming(ctx, at, at); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatal(err)
	}
}

func status(err error) int {
	if err == nil {
		return http.StatusOK
	}
	return problem.From(err).Status
}

func TestAuthzCheck(t *testing.T) {
	a := NewAuthz()
	a.Grant(User1, "discord.guild.read", authzclient.Scope{IDs: []string{G}})
	a.Grant(User1, "discord.guild.authorize", authzclient.Scope{All: true})
	cases := []struct {
		name string
		ctx  context.Context
		perm string
		id   string
		want int
	}{
		{"anonymous", context.Background(), "discord.guild.read", G, http.StatusUnauthorized},
		{"scoped", As(User1), "discord.guild.read", G, http.StatusOK},
		{"out of scope", As(User1), "discord.guild.read", "200", http.StatusForbidden},
		{"not granted", As(User1), "discord.guild.update", G, http.StatusForbidden},
		{"other user", As("u2"), "discord.guild.read", G, http.StatusForbidden},
		{"no step-up", As(User1), "discord.guild.authorize", "200", http.StatusForbidden},
	}
	for _, c := range cases {
		if got := status(a.Check(c.ctx, c.perm, store.GuildARN(c.id))); got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
	if err := a.Check(As(User1), "discord.guild.authorize", store.GuildARN("200")); problem.From(err).Code != "step_up_required" {
		t.Fatalf("step-up code: %v", err)
	}
	a.StepUp[User1] = true
	if err := a.Check(As(User1), "discord.guild.authorize", store.GuildARN("200")); err != nil {
		t.Fatal(err)
	}
	a.Fail = true
	if got := status(a.Check(As(User1), "discord.guild.read", store.GuildARN(G))); got != http.StatusServiceUnavailable {
		t.Fatal(got)
	}
}

func TestAuthzLookupAndRoles(t *testing.T) {
	a, ctx := NewAuthz(), context.Background()
	a.Grant(User1, "discord.guild.read", authzclient.Scope{IDs: []string{G}})
	a.Grant(User1, "discord.guild.update", authzclient.Scope{All: true})
	if s, err := a.Lookup(As(User1), "discord.guild.read"); err != nil || !slices.Equal(s.IDs, []string{G}) || s.All {
		t.Fatalf("lookup %+v %v", s, err)
	}
	if s, err := a.Lookup(As("u2"), "discord.guild.read"); err != nil || s.All || len(s.IDs) != 0 {
		t.Fatalf("no grant %+v %v", s, err)
	}
	a.SetRoles(User1, IntranetA, IntranetB)
	roles, err := a.UserRoles(ctx, []string{User1, "u2"})
	if err != nil || !slices.Equal(roles[User1], []string{"DEF", IntranetA, IntranetB}) || !slices.Equal(roles["u2"], []string{"DEF"}) {
		t.Fatalf("roles %v %v", roles, err)
	}
	a.Fail = true
	if _, err := a.Lookup(As(User1), "discord.guild.read"); err == nil {
		t.Fatal("lookup must fail")
	}
	if _, err := a.UserRoles(ctx, []string{User1}); err == nil {
		t.Fatal("roles must fail")
	}
}

func TestFixtures(t *testing.T) {
	e := New(t)
	ctx := context.Background()
	g := e.Authorized(t, G)
	if g.ID != G || !g.Authorized() || g.AuthorizedBy != User1 {
		t.Fatalf("guild %+v", g)
	}
	roles, err := e.Discord.Roles(ctx, G)
	if err != nil || len(roles) != 7 {
		t.Fatalf("roles %v %v", roles, err)
	}
	e.AddGuild(t, "200")
	if g, found, err := store.Get[model.Guild](ctx, e.Store.Guilds, store.ByID("200")); !found || err != nil || g.Status != model.StatusPending {
		t.Fatalf("pending guild %+v %v %v", g, found, err)
	}
	e.Link(t, User1, Discord1)
	l, found, err := store.Get[model.Link](ctx, e.Store.Links, store.ByID(User1))
	if !found || err != nil || l.DiscordUserID != Discord1 || !l.LinkedAt.Equal(e.Clock.Now()) {
		t.Fatalf("link %+v %v %v", l, found, err)
	}
}
