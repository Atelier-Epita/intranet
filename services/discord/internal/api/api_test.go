package api

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/eventsync"
	. "github.com/Atelier-Epita/intranet/services/discord/internal/testenv"
)

func TestConfig(t *testing.T) {
	x := newHarness(t)
	var c configView
	x.Expect(x.Call(http.MethodGet, "/v1/discord/config", admin, nil), http.StatusOK, &c)
	if !c.Enabled || c.ApplicationID != "42" || !strings.Contains(c.InstallURL, "permissions=17601044415488") ||
		!strings.Contains(c.InstallURL, "scope=bot") || strings.Contains(c.InstallURL, "applications.commands") {
		t.Fatalf("config %+v", c)
	}
	// Without step-up the install link is still shown (holding the permission is enough to see).
	x.Expect(x.Call(http.MethodGet, "/v1/discord/config", noStepUp, nil), http.StatusOK, &c)
	if c.InstallURL == "" {
		t.Fatal("install url for authorize holders")
	}
	x.Expect(x.Call(http.MethodGet, "/v1/discord/config", member, nil), http.StatusOK, &c)
	if c.InstallURL != "" {
		t.Fatal("no install url without authorize")
	}
	x.Expect(x.Call(http.MethodGet, "/v1/discord/config", "", nil), http.StatusUnauthorized, nil)
	x.env.Authz.Fail = true
	x.Expect(x.Call(http.MethodGet, "/v1/discord/config", member, nil), http.StatusServiceUnavailable, nil)
	// Disabled: only /config answers.
	x.env.Authz.Fail, x.h.Enabled = false, false
	x.Expect(x.Call(http.MethodGet, "/v1/discord/config", admin, nil), http.StatusOK, &c)
	if c.Enabled || c.InstallURL != "" {
		t.Fatalf("disabled %+v", c)
	}
	w := x.Call(http.MethodGet, "/v1/discord/guilds", admin, nil)
	if x.Expect(w, http.StatusServiceUnavailable, nil); testkit.Code(w) != "discord_disabled" {
		t.Fatal(w.Body.String())
	}
}

func TestGuildAdministration(t *testing.T) {
	x := newHarness(t)
	x.env.AddGuild(t, G)
	x.env.AddGuild(t, "200")
	var page pagination.Page[Guild]
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds?status=pending", admin, nil), http.StatusOK, &page)
	if len(page.Items) != 2 || page.Items[0].Name != "Guild 100" || page.Items[0].BotTopRolePosition != 10 {
		t.Fatalf("pending %+v", page)
	}
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds?status=pending", reader, nil), http.StatusOK, &page)
	if len(page.Items) != 0 {
		t.Fatal("pending guilds need authorize")
	}
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds?status=nope", admin, nil), http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds/"+G, reader, nil), http.StatusNotFound, nil)
	// Authorize needs the permission and a step-up.
	x.Expect(x.Call(http.MethodPost, "/v1/discord/guilds/"+G+"/authorize", reader, nil), http.StatusForbidden, nil)
	w := x.Call(http.MethodPost, "/v1/discord/guilds/"+G+"/authorize", noStepUp, nil)
	if x.Expect(w, http.StatusForbidden, nil); testkit.Code(w) != "step_up_required" {
		t.Fatal(w.Body.String())
	}
	var g Guild
	x.Expect(x.Call(http.MethodPost, "/v1/discord/guilds/"+G+"/authorize", admin, nil), http.StatusOK, &g)
	if g.Status != "authorized" || g.AuthorizedAt == nil || g.Name != "Guild 100" {
		t.Fatalf("authorized %+v", g)
	}
	x.Expect(x.Call(http.MethodPost, "/v1/discord/guilds/"+G+"/authorize", admin, nil), http.StatusConflict, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/discord/guilds/999/authorize", admin, nil), http.StatusNotFound, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds/a:b", admin, nil), http.StatusNotFound, nil)
	// The reader sees the authorized guild only.
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds", reader, nil), http.StatusOK, &page)
	if len(page.Items) != 1 || page.Items[0].ID != G {
		t.Fatalf("reader list %+v", page)
	}
	page = pagination.Page[Guild]{}
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds?limit=1", admin, nil), http.StatusOK, &page)
	if len(page.Items) != 1 || page.NextCursor == "" {
		t.Fatalf("admin list %+v", page)
	}
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds/"+G, reader, nil), http.StatusOK, &g)
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds/200", admin, nil), http.StatusOK, &g)
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds/200", reader, nil), http.StatusForbidden, nil)
	// Settings.
	x.Expect(x.Call(http.MethodPatch, "/v1/discord/guilds/"+G, reader, map[string]any{"event_sync": true}), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodPatch, "/v1/discord/guilds/200", admin, map[string]any{"event_sync": true}), http.StatusNotFound, nil)
	x.Expect(x.Call(http.MethodPatch, "/v1/discord/guilds/"+G, admin, map[string]any{"event_sync": true}), http.StatusOK, &g)
	if !g.EventSync {
		t.Fatal("event sync")
	}
	x.Expect(x.Call(http.MethodPost, "/v1/discord/guilds/"+G+"/resync", admin, nil), http.StatusAccepted, nil)
	// Revoke (and leave).
	x.Expect(x.Call(http.MethodPost, "/v1/discord/guilds/"+G+"/revoke", reader, nil), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/discord/guilds/"+G+"/revoke", admin, map[string]any{"leave": true}), http.StatusNoContent, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/discord/guilds/200/revoke", admin, nil), http.StatusNoContent, nil)
	if x.env.Discord.Calls["LeaveGuild"] != 1 {
		t.Fatal("leave once")
	}
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds", admin, nil), http.StatusOK, &page)
	if len(page.Items) != 0 {
		t.Fatalf("revoked %+v", page)
	}
}

func TestBrowse(t *testing.T) {
	x := newHarness(t)
	x.env.Authorized(t, G)
	x.env.Discord.AddChannels(G, discordapi.Channel{ID: "11", Name: "general", Type: "text", Position: 1},
		discordapi.Channel{ID: "10", Name: "Info", Type: "category", Position: 0})
	x.env.Discord.AddMember(G, discordapi.User{ID: Discord1, Username: "alice", DisplayName: "Alice"}, RoleA)
	x.env.Discord.AddMember(G, discordapi.User{ID: "600", Username: "bob"})
	x.env.Link(t, User1, Discord1)
	var channels pagination.Page[Channel]
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds/"+G+"/channels?limit=1", reader, nil), http.StatusOK, &channels)
	if len(channels.Items) != 1 || channels.Items[0].ID != "10" || channels.NextCursor == "" {
		t.Fatalf("channels %+v", channels)
	}
	next := channels.NextCursor
	channels = pagination.Page[Channel]{}
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds/"+G+"/channels?cursor="+next, reader, nil), http.StatusOK, &channels)
	if len(channels.Items) != 1 || channels.Items[0].ID != "11" || channels.NextCursor != "" {
		t.Fatalf("channels page 2 %+v", channels)
	}
	var roles pagination.Page[Role]
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds/"+G+"/roles", reader, nil), http.StatusOK, &roles)
	if len(roles.Items) != 7 || roles.Items[0].ID != RoleHigh || roles.Items[0].Assignable {
		t.Fatalf("roles %+v", roles)
	}
	for _, r := range roles.Items {
		if r.ID == RoleMod && (!r.Privileged || r.Assignable) {
			t.Fatalf("privileged role %+v", r)
		}
	}
	var members pagination.Page[Member]
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds/"+G+"/members?limit=2", reader, nil), http.StatusOK, &members)
	if len(members.Items) != 2 || members.NextCursor == "" || !members.Items[1].Linked || members.Items[1].DisplayName != "Alice" {
		t.Fatalf("members %+v", members)
	}
	next = members.NextCursor
	members = pagination.Page[Member]{}
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds/"+G+"/members?cursor="+next, reader, nil), http.StatusOK, &members)
	if len(members.Items) != 1 || members.Items[0].UserID != "600" || members.Items[0].Linked {
		t.Fatalf("members page 2 %+v", members)
	}
	members = pagination.Page[Member]{}
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds/"+G+"/members?query=ali", reader, nil), http.StatusOK, &members)
	if len(members.Items) != 1 || members.NextCursor != "" {
		t.Fatalf("search %+v", members)
	}
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds/"+G+"/members?query="+strings.Repeat("a", 101), reader, nil), http.StatusBadRequest, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds/"+G+"/members?limit=0", reader, nil), http.StatusBadRequest, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds/"+G+"/channels", member, nil), http.StatusForbidden, nil)
	// Events pushed to the guild.
	now := x.env.Clock.Now()
	x.env.Source.Put(eventsync.PublicEvent{ID: "E1", Title: "A", Next: &eventsync.Slot{StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour)}})
	x.Expect(x.Call(http.MethodPatch, "/v1/discord/guilds/"+G, admin, map[string]any{"event_sync": true}), http.StatusOK, nil)
	var events pagination.Page[SyncedEvent]
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds/"+G+"/events", reader, nil), http.StatusOK, &events)
	if len(events.Items) != 1 || events.Items[0].IntranetEventID != "E1" || events.Items[0].DiscordEventID == "" {
		t.Fatalf("events %+v", events)
	}
	// Discord failures are reported.
	x.env.Discord.Fail = true
	for _, p := range []string{"channels", "roles", "members"} {
		x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds/"+G+"/"+p, reader, nil), http.StatusServiceUnavailable, nil)
	}
	x.env.Discord.Fail = false
	x.env.Discord.RemoveGuild(G)
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds/"+G+"/channels", reader, nil), http.StatusNotFound, nil)
}

func TestRoleMappings(t *testing.T) {
	x := newHarness(t)
	x.env.Authorized(t, G)
	x.env.Discord.AddMember(G, discordapi.User{ID: Discord1})
	x.env.Link(t, User1, Discord1)
	x.env.Authz.SetRoles(User1, IntranetA)
	path := "/v1/discord/guilds/" + G + "/role-mappings/" + IntranetA
	var m RoleMapping
	x.Expect(x.Call(http.MethodPut, path, admin, map[string]any{"discord_role_ids": []string{RoleA}}), http.StatusOK, &m)
	if m.IntranetRoleID != IntranetA || len(m.DiscordRoleIDs) != 1 {
		t.Fatalf("mapping %+v", m)
	}
	if got := x.env.Discord.MemberRoles(G, Discord1); len(got) != 1 || got[0] != RoleA {
		t.Fatalf("reconciled after put: %v", got)
	}
	for _, bad := range []string{RoleHigh, RoleMod} {
		w := x.Call(http.MethodPut, path, admin, map[string]any{"discord_role_ids": []string{bad}})
		if x.Expect(w, http.StatusUnprocessableEntity, nil); !strings.Contains(w.Body.String(), "not_assignable") {
			t.Fatal(w.Body.String())
		}
	}
	x.Expect(x.Call(http.MethodPut, path, admin, map[string]any{"discord_role_ids": []string{"abc"}}), http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodPut, path, admin, map[string]any{"discord_role_ids": slices.Repeat([]string{RoleA}, 26)}), http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodPut, path, admin, map[string]any{}), http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodPut, path, reader, map[string]any{"discord_role_ids": []string{RoleA}}), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodPut, "/v1/discord/guilds/"+G+"/role-mappings/not-a-ulid", admin, map[string]any{"discord_role_ids": []string{RoleA}}), http.StatusNotFound, nil)
	var page pagination.Page[RoleMapping]
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds/"+G+"/role-mappings", reader, nil), http.StatusOK, &page)
	if len(page.Items) != 1 {
		t.Fatalf("mappings %+v", page)
	}
	x.Expect(x.Call(http.MethodDelete, path, admin, nil), http.StatusNoContent, nil)
	if got := x.env.Discord.MemberRoles(G, Discord1); len(got) != 0 {
		t.Fatalf("reconciled after delete: %v", got)
	}
	x.Expect(x.Call(http.MethodDelete, path, admin, nil), http.StatusNotFound, nil)
	for _, action := range []string{"discord.role_mapping.put", "discord.role_mapping.delete"} {
		if a := x.env.Audits(t, action); len(a) != 1 || a[0].Resource != "atl:discord:*:guild/100/role-mapping/"+IntranetA {
			t.Fatalf("%s audits %+v", action, a)
		}
	}
	x.Expect(x.Call(http.MethodDelete, "/v1/discord/guilds/"+G+"/role-mappings/x", admin, nil), http.StatusNotFound, nil)
}

func TestAccountLink(t *testing.T) {
	x := newHarness(t)
	var v struct {
		Linked        bool   `json:"linked"`
		DiscordUserID string `json:"discord_user_id"`
		Username      string `json:"username"`
	}
	x.Expect(x.Call(http.MethodGet, "/v1/discord/me/link", User1, nil), http.StatusOK, &v)
	if v.Linked {
		t.Fatal("not linked")
	}
	x.Expect(x.Call(http.MethodGet, "/v1/discord/me/link", "ukey:"+User1, nil), http.StatusForbidden, nil)
	var s startView
	x.Expect(x.Call(http.MethodPost, "/v1/discord/me/link", User1, nil), http.StatusOK, &s)
	u, _ := url.Parse(s.AuthorizeURL)
	state := u.Query().Get("state")
	var st struct {
		Verifier string `bson:"verifier"`
	}
	if err := x.env.Store.LinkStates.FindOne(t.Context(), map[string]any{"user_id": User1}).Decode(&st); err != nil {
		t.Fatal(err)
	}
	x.env.Discord.AddCode("code", st.Verifier, discordapi.User{ID: Discord1, Username: "alice"})
	x.Expect(x.Call(http.MethodPost, "/v1/discord/me/link/callback", User1, map[string]any{"code": "code"}), http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/discord/me/link/callback", User1, map[string]any{"code": "code", "state": state}), http.StatusOK, &v)
	if !v.Linked || v.DiscordUserID != Discord1 || v.Username != "alice" {
		t.Fatalf("linked %+v", v)
	}
	x.Expect(x.Call(http.MethodDelete, "/v1/discord/me/link", User1, nil), http.StatusNoContent, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/discord/me/link/callback", User1, map[string]any{"code": "code", "state": state}), http.StatusBadRequest, nil)
	for _, action := range []string{"discord.link.create", "discord.link.delete"} {
		if a := x.env.Audits(t, action); len(a) != 1 || a[0].Resource != "atl:discord:*:link/"+User1 {
			t.Fatalf("%s audits %+v", action, a)
		}
	}
}

func TestErrors(t *testing.T) {
	x := newHarness(t)
	x.env.Authorized(t, G)
	x.env.Discord.AddMember(G, discordapi.User{ID: Discord1})
	x.env.Link(t, User1, Discord1)
	if _, err := x.env.Roles.PutMapping(Service(), G, "DEF", []string{RoleA}); err != nil {
		t.Fatal(err)
	}
	if err := x.env.Roles.ReconcileUser(Service(), User1); err != nil {
		t.Fatal(err)
	}
	x.Expect(x.Call(http.MethodPost, "/v1/discord/guilds/"+G+"/revoke", admin, "{"), http.StatusBadRequest, nil)
	x.env.Discord.Fail = true
	x.Expect(x.Call(http.MethodDelete, "/v1/discord/me/link", User1, nil), http.StatusServiceUnavailable, nil)
	var page pagination.Page[Guild]
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds", admin, nil), http.StatusOK, &page) // degraded: no names
	if len(page.Items) != 1 || page.Items[0].Name != "" {
		t.Fatalf("degraded %+v", page)
	}
	x.env.Discord.Fail = false
	x.env.Authz.Fail = true
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds", admin, nil), http.StatusServiceUnavailable, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds?status=pending", admin, nil), http.StatusServiceUnavailable, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds/"+G, admin, nil), http.StatusServiceUnavailable, nil)
	x.env.Authz.Fail = false
	// A revocation failing midway leaves the guild revoking: hidden, only the revoke can be retried.
	x.env.Discord.Fail = true
	x.Expect(x.Call(http.MethodPost, "/v1/discord/guilds/"+G+"/revoke", admin, nil), http.StatusServiceUnavailable, nil)
	x.env.Discord.Fail = false
	page = pagination.Page[Guild]{}
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds", admin, nil), http.StatusOK, &page)
	if len(page.Items) != 0 {
		t.Fatalf("revoking guild listed %+v", page)
	}
	x.Expect(x.Call(http.MethodGet, "/v1/discord/guilds/"+G, admin, nil), http.StatusNotFound, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/discord/guilds/"+G+"/authorize", admin, nil), http.StatusConflict, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/discord/guilds/"+G+"/revoke", admin, nil), http.StatusNoContent, nil)
	// Without override, background jobs run after the response.
	x.env.Authorized(t, "200")
	x.h.Background = nil
	x.Expect(x.Call(http.MethodPut, "/v1/discord/guilds/200/role-mappings/"+IntranetA, admin,
		map[string]any{"discord_role_ids": []string{RoleA}}), http.StatusOK, nil)
	x.env.Discord.AddMember("200", discordapi.User{ID: Discord1})
	x.env.Authz.SetRoles(User1, IntranetA)
	x.Expect(x.Call(http.MethodPost, "/v1/discord/guilds/200/resync", admin, nil), http.StatusAccepted, nil)
	for range 200 {
		if len(x.env.Discord.MemberRoles("200", Discord1)) == 1 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the resync did not run")
}
