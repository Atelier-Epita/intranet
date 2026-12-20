package api

import (
	"net/http"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/discord/internal/eventsync"

	. "github.com/Atelier-Epita/intranet/services/discord/internal/testenv"
)

// TestBadCursor checks every paginated guild list refuses a malformed cursor.
func TestBadCursor(t *testing.T) {
	x := newHarness(t)
	x.env.Authorized(t, G)
	for _, list := range []string{"channels", "roles", "members", "role-mappings", "events"} {
		w := x.call(http.MethodGet, "/v1/discord/guilds/"+G+"/"+list+"?cursor=%25%25", admin, nil)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d: %s", list, w.Code, w.Body.String())
		}
	}
}

// TestDiscordDown checks the live Discord reads surface the dependency failure.
func TestDiscordDown(t *testing.T) {
	x := newHarness(t)
	x.env.Authorized(t, G)
	x.env.Discord.Fail = true
	for _, list := range []string{"channels", "roles", "members"} {
		x.expect(x.call(http.MethodGet, "/v1/discord/guilds/"+G+"/"+list, admin, nil), http.StatusServiceUnavailable, nil)
	}
	// Turning the sync off must delete the pushed events first: a Discord failure aborts it.
	on, off := true, false
	x.env.Discord.Fail = false
	now := x.env.Clock.Now()
	x.env.Source.Put(eventsync.PublicEvent{ID: "E1", Title: "A", Next: &eventsync.Slot{StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour)}})
	x.expect(x.call(http.MethodPatch, "/v1/discord/guilds/"+G, admin, patchBody{EventSync: &on}), http.StatusOK, nil)
	x.env.Discord.Fail = true
	x.expect(x.call(http.MethodPatch, "/v1/discord/guilds/"+G, admin, patchBody{EventSync: &off}), http.StatusServiceUnavailable, nil)
	if len(x.env.Discord.Events(G)) != 1 {
		t.Fatal("the pushed event must be kept")
	}
	var g Guild
	x.expect(x.call(http.MethodGet, "/v1/discord/guilds/"+G, admin, nil), http.StatusOK, &g) // degraded: no name
	if g.ID != G || g.Name != "" || !g.EventSync {
		t.Fatalf("degraded %+v", g)
	}
	x.expect(x.call(http.MethodPatch, "/v1/discord/guilds/"+G, admin, "{"), http.StatusBadRequest, nil)
}

func TestResyncGuild(t *testing.T) {
	x := newHarness(t)
	x.env.Authorized(t, G)
	ctx := Service()
	x.env.Link(t, User1, Discord1)
	if _, err := x.env.Roles.PutMapping(ctx, G, "DEF", []string{RoleA}); err != nil {
		t.Fatal(err)
	}
	if err := x.h.resyncGuild(ctx, G); err != nil {
		t.Fatal(err)
	}
	x.env.Source.Fail = true
	if err := x.h.resyncGuild(ctx, G); err == nil {
		t.Fatal("event source failure must surface")
	}
	x.env.Source.Fail = false
	x.env.Discord.Fail = true
	if err := x.h.resyncGuild(ctx, G); err == nil {
		t.Fatal("discord failure must surface")
	}
}
