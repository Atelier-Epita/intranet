package guilds_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/eventsync"
	"github.com/Atelier-Epita/intranet/services/discord/internal/guilds"
	"github.com/Atelier-Epita/intranet/services/discord/internal/model"
	. "github.com/Atelier-Epita/intranet/services/discord/internal/testenv"
)

func TestLifecycle(t *testing.T) {
	e := New(t)
	ctx := Service()
	e.AddGuild(t, G)
	e.AddGuild(t, "200")
	if err := e.Guilds.Joined(ctx, G); err != nil { // known: unchanged
		t.Fatal(err)
	}
	g, err := e.Guilds.Get(ctx, G)
	if err != nil || g.Status != model.StatusPending {
		t.Fatalf("pending %+v %v", g, err)
	}
	if _, err := e.Guilds.Get(ctx, "999"); problem.From(err).Status != http.StatusNotFound {
		t.Fatal("unknown guild")
	}
	g, err = e.Guilds.Authorize(testkit.As(User1), G)
	if err != nil || !g.Authorized() || g.AuthorizedBy != User1 || g.AuthorizedAt == nil {
		t.Fatalf("authorize %+v %v", g, err)
	}
	if _, err := e.Guilds.Authorize(testkit.As(User1), G); problem.From(err).Status != http.StatusConflict {
		t.Fatal("authorize twice")
	}
	// Audit records hold ARNs and IDs only.
	joins, authorizations := e.Audits(t, "discord.guild.join"), e.Audits(t, "discord.guild.authorize")
	if len(joins) != 2 || len(authorizations) != 1 || authorizations[0].Resource != "atl:discord:*:guild/100" {
		t.Fatalf("audits %+v %+v", joins, authorizations)
	}
	for _, raw := range e.Raw(t, "") {
		if strings.Contains(string(raw), "Guild 100") {
			t.Fatalf("guild name in %s", raw)
		}
	}
	all := guilds.Filter{Authorized: true, AllAuthorized: true, Pending: true}
	cases := []struct {
		f    guilds.Filter
		want int
	}{
		{all, 2},
		{guilds.Filter{Authorized: true, AuthorizedIDs: []string{G}}, 1},
		{guilds.Filter{Authorized: true, AuthorizedIDs: []string{"200"}}, 0},
		{guilds.Filter{Authorized: true}, 0},
		{guilds.Filter{Pending: true}, 1},
	}
	for _, c := range cases {
		p, err := e.Guilds.List(ctx, c.f, "", 10)
		if err != nil || len(p) != c.want {
			t.Errorf("%+v: %d %v", c.f, len(p), err)
		}
	}
	// The bot was removed from guild 200 while offline: discovery forgets it.
	e.Discord.RemoveGuild("200")
	if err := e.Guilds.Discover(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Guilds.Get(ctx, "200"); problem.From(err).Status != http.StatusNotFound {
		t.Fatal("200 must be forgotten")
	}
}

func TestAuthorizeGoneGuild(t *testing.T) {
	e := New(t)
	e.AddGuild(t, G)
	e.Discord.RemoveGuild(G)
	if _, err := e.Guilds.Authorize(testkit.As(User1), G); problem.From(err).Status != http.StatusNotFound {
		t.Fatalf("gone guild: %v", err)
	}
	e.AddGuild(t, "300")
	e.Discord.Fail = true
	if _, err := e.Guilds.Authorize(testkit.As(User1), "300"); err == nil {
		t.Fatal("discord down")
	}
	if err := e.Guilds.Discover(Service()); err == nil {
		t.Fatal("discord down")
	}
}

func TestRevoke(t *testing.T) {
	e := New(t)
	e.Authorized(t, G)
	ctx := Service()
	e.Discord.AddMember(G, discordapi.User{ID: Discord1})
	e.Link(t, User1, Discord1)
	if _, err := e.Roles.PutMapping(ctx, G, "DEF", []string{RoleA}); err != nil {
		t.Fatal(err)
	}
	if err := e.Roles.ReconcileUser(ctx, User1); err != nil || len(e.Discord.MemberRoles(G, Discord1)) != 1 {
		t.Fatal(err)
	}
	if _, err := e.Guilds.SetEventSync(ctx, G, true); err != nil {
		t.Fatal(err)
	}
	now := e.Clock.Now()
	e.Source.Put(eventsync.PublicEvent{ID: "E1", Title: "A", Next: &eventsync.Slot{StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour)}})
	if err := e.Events.SyncAll(ctx); err != nil || len(e.Discord.Events(G)) != 1 {
		t.Fatal(err)
	}
	if err := e.Guilds.Revoke(testkit.As(User1), G, true); err != nil {
		t.Fatal(err)
	}
	if len(e.Discord.MemberRoles(G, Discord1)) != 0 || len(e.Discord.Events(G)) != 0 || e.Discord.Calls["LeaveGuild"] != 1 {
		t.Fatalf("revoke must undo everything: %v %v", e.Discord.MemberRoles(G, Discord1), e.Discord.Events(G))
	}
	if err := e.Guilds.Revoke(ctx, G, false); problem.From(err).Status != http.StatusNotFound {
		t.Fatal("revoke twice")
	}
	if err := e.Guilds.Left(ctx, "999"); err != nil {
		t.Fatal(err)
	}
}

func TestInfoCache(t *testing.T) {
	e := New(t)
	e.AddGuild(t, G)
	c := &guilds.InfoCache{API: e.Discord, Roles: e.Roles, TTL: time.Minute}
	ctx := context.Background()
	i, err := c.Get(ctx, G)
	if err != nil || i.Name != "Guild 100" || i.BotTopRolePosition != 10 {
		t.Fatalf("info %+v %v", i, err)
	}
	m, err := c.Many(ctx, []string{G})
	if err != nil || len(m) != 1 || e.Discord.Calls["Guilds"] != 0 {
		t.Fatalf("cached many %+v %v", m, err)
	}
	if m, err := c.Many(ctx, []string{G, "999"}); err != nil || len(m) != 1 {
		t.Fatalf("left guilds are skipped %+v %v", m, err)
	}
	e.AddGuild(t, "200")
	if m, err := c.Many(ctx, []string{"200"}); err != nil || m["200"].Name != "Guild 200" {
		t.Fatalf("many %+v %v", m, err)
	}
	e.Discord.Fail = true
	if _, err := c.Get(ctx, "300"); err == nil {
		t.Fatal("discord down")
	}
	if _, err := c.Many(ctx, []string{"300"}); err == nil {
		t.Fatal("discord down")
	}
}

func TestRevokeInterrupted(t *testing.T) {
	e := New(t)
	e.Authorized(t, G)
	ctx := Service()
	e.Discord.AddMember(G, discordapi.User{ID: Discord1})
	e.Link(t, User1, Discord1)
	if _, err := e.Roles.PutMapping(ctx, G, "DEF", []string{RoleA}); err != nil {
		t.Fatal(err)
	}
	if err := e.Roles.ReconcileUser(ctx, User1); err != nil || len(e.Discord.MemberRoles(G, Discord1)) != 1 {
		t.Fatal(err)
	}
	e.Discord.Fail = true
	if err := e.Guilds.Revoke(testkit.As(User1), G, true); err == nil {
		t.Fatal("discord down")
	}
	e.Discord.Fail = false
	g, err := e.Guilds.Get(ctx, G)
	if err != nil || g.Status != model.StatusRevoking || !g.RevokeLeave {
		t.Fatalf("revoking %+v %v", g, err)
	}
	// A revoking guild is neither listed nor acted upon, and cannot be authorized again.
	all := guilds.Filter{Authorized: true, AllAuthorized: true, Pending: true}
	if p, err := e.Guilds.List(ctx, all, "", 10); err != nil || len(p) != 0 {
		t.Fatalf("listed %+v %v", p, err)
	}
	if _, err := e.Guilds.Authorize(testkit.As(User1), G); problem.From(err).Status != http.StatusConflict {
		t.Fatalf("authorize revoking: %v", err)
	}
	e.Discord.RemoveRoleByHand(G, Discord1, RoleA)
	if err := e.Roles.ReconcileAll(ctx); err != nil || len(e.Discord.MemberRoles(G, Discord1)) != 0 {
		t.Fatalf("no grant in a revoking guild: %v", err)
	}
	// The reconcile finishes the revocation (leave asked the first time).
	if err := e.Guilds.FinishRevokes(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Guilds.Get(ctx, G); problem.From(err).Status != http.StatusNotFound || e.Discord.Calls["LeaveGuild"] != 1 {
		t.Fatalf("finished: %v", err)
	}
	if err := e.Guilds.FinishRevokes(ctx); err != nil {
		t.Fatal(err)
	}
}
