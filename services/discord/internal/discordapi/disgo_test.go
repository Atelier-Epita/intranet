package discordapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/disgoorg/disgo/discord"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// fakeREST is a minimal Discord REST server.
type fakeREST struct {
	mu      sync.Mutex
	reasons []string
	bodies  map[string]map[string]any
	auth    []string
}

func (f *fakeREST) handler(t *testing.T) http.Handler {
	mux := http.NewServeMux()
	j := func(v any) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			f.mu.Lock()
			f.auth = append(f.auth, r.Header.Get("Authorization"))
			if reason := r.Header.Get("X-Audit-Log-Reason"); reason != "" {
				f.reasons = append(f.reasons, reason)
			}
			if r.Body != nil {
				var body map[string]any
				if b, _ := io.ReadAll(r.Body); len(b) > 0 && json.Unmarshal(b, &body) == nil {
					f.bodies[r.Method+" "+r.URL.Path] = body
				}
			}
			f.mu.Unlock()
			if v == nil {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(v)
		}
	}
	status := func(code int, msg string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(code)
			_, _ = w.Write([]byte(`{"code":10004,"message":"` + msg + `"}`))
		}
	}
	member := map[string]any{"user": map[string]any{"id": "500", "username": "alice", "global_name": "Alice"}, "nick": "Al", "roles": []string{"120"}}
	mux.HandleFunc("GET /users/@me", func(w http.ResponseWriter, r *http.Request) {
		id := "1"
		if strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			id = "500"
		}
		j(map[string]any{"id": id, "username": "u"})(w, r)
	})
	mux.HandleFunc("GET /users/@me/guilds", j([]map[string]any{{"id": "100", "name": "Lab", "icon": "abc"}}))
	mux.HandleFunc("GET /guilds/100", j(map[string]any{"id": "100", "name": "Lab"}))
	mux.HandleFunc("GET /guilds/404", status(http.StatusNotFound, "Unknown Guild"))
	mux.HandleFunc("GET /guilds/403/roles", status(http.StatusForbidden, "Missing Access"))
	mux.HandleFunc("GET /guilds/500/roles", status(http.StatusInternalServerError, "oops"))
	mux.HandleFunc("GET /guilds/400/roles", status(http.StatusBadRequest, "bad"))
	mux.HandleFunc("GET /guilds/100/channels", j([]map[string]any{
		{"id": "10", "type": 4, "name": "Info", "position": 0, "guild_id": "100"},
		{"id": "11", "type": 0, "name": "general", "position": 1, "parent_id": "10", "guild_id": "100"},
		{"id": "12", "type": 15, "name": "forum", "position": 2, "guild_id": "100"},
	}))
	mux.HandleFunc("GET /guilds/100/roles", j([]map[string]any{{"id": "120", "name": "A", "position": 5, "color": 255, "managed": false, "permissions": "8"}}))
	mux.HandleFunc("GET /guilds/100/members/500", j(member))
	mux.HandleFunc("GET /guilds/100/members", j([]any{member}))
	mux.HandleFunc("GET /guilds/100/members/search", j([]any{member}))
	mux.HandleFunc("PUT /guilds/100/members/500/roles/120", j(nil))
	mux.HandleFunc("DELETE /guilds/100/members/500/roles/120", j(nil))
	mux.HandleFunc("DELETE /guilds/100/members/500/roles/404", status(http.StatusNotFound, "Unknown Role"))
	mux.HandleFunc("DELETE /users/@me/guilds/100", j(nil))
	mux.HandleFunc("POST /guilds/100/scheduled-events", j(map[string]any{"id": "900", "guild_id": "100", "name": "x"}))
	mux.HandleFunc("PATCH /guilds/100/scheduled-events/900", j(map[string]any{"id": "900", "guild_id": "100", "name": "x"}))
	mux.HandleFunc("DELETE /guilds/100/scheduled-events/900", j(nil))
	mux.HandleFunc("DELETE /guilds/100/scheduled-events/404", status(http.StatusNotFound, "Unknown Event"))
	mux.HandleFunc("PATCH /guilds/100/scheduled-events/404", status(http.StatusNotFound, "Unknown Event"))
	mux.HandleFunc("GET /users/500", j(map[string]any{"id": "500", "username": "alice"}))
	mux.HandleFunc("POST /oauth2/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		switch {
		case r.Form.Get("code") == "bad":
			status(http.StatusBadRequest, "invalid_grant")(w, r)
		case r.Form.Get("code") == "down":
			status(http.StatusBadGateway, "down")(w, r)
		case r.Form.Get("code") == "weird":
			status(http.StatusForbidden, "no")(w, r)
		case r.Form.Get("code_verifier") != "ver" || r.Form.Get("client_secret") != "sec" || r.Header.Get("Authorization") != "":
			t.Errorf("token request %v %q", r.Form, r.Header.Get("Authorization"))
			status(http.StatusBadRequest, "invalid_grant")(w, r)
		default:
			j(map[string]any{"access_token": "utok", "token_type": "Bearer", "scope": "identify"})(w, r)
		}
	})
	return mux
}

func newDisgo(t *testing.T) (*Disgo, *fakeREST) {
	f := &fakeREST{bodies: map[string]map[string]any{}}
	srv := httptest.NewServer(f.handler(t))
	t.Cleanup(srv.Close)
	d := NewDisgo(Options{BotToken: "btok", ApplicationID: "42", ClientSecret: "sec", BaseURL: srv.URL})
	return d, f
}

func TestDisgoReads(t *testing.T) {
	d, f := newDisgo(t)
	ctx := context.Background()
	if id, err := d.BotUserID(ctx); err != nil || id != "1" {
		t.Fatalf("bot %s %v", id, err)
	}
	if _, err := d.BotUserID(ctx); err != nil {
		t.Fatal(err)
	}
	gs, err := d.Guilds(ctx)
	if err != nil || len(gs) != 1 || gs[0].Name != "Lab" || !strings.Contains(gs[0].IconURL, "abc") {
		t.Fatalf("guilds %+v %v", gs, err)
	}
	if g, err := d.Guild(ctx, "100"); err != nil || g.Name != "Lab" {
		t.Fatalf("guild %+v %v", g, err)
	}
	cs, err := d.Channels(ctx, "100")
	if err != nil || len(cs) != 3 || cs[0].Type != ChannelCategory || cs[1].ParentID != "10" || cs[2].Type != ChannelForum {
		t.Fatalf("channels %+v %v", cs, err)
	}
	rs, err := d.Roles(ctx, "100")
	if err != nil || rs[0].Color != 255 || rs[0].Position != 5 || !rs[0].Privileged() {
		t.Fatalf("roles %+v %v", rs, err)
	}
	m, err := d.Member(ctx, "100", "500")
	if err != nil || m.Nick != "Al" || m.User.DisplayName != "Alice" || m.RoleIDs[0] != "120" {
		t.Fatalf("member %+v %v", m, err)
	}
	if u, err := d.User(ctx, "500"); err != nil || u.Username != "alice" {
		t.Fatalf("user %+v %v", u, err)
	}
	if f.auth[0] != "Bot btok" {
		t.Fatalf("auth %v", f.auth)
	}
}

// TestContract checks the fake used by the other packages answers like the real client.
func TestContract(t *testing.T) {
	disgo, _ := newDisgo(t)
	fake := NewFake()
	fake.AddGuild(Guild{ID: "100", Name: "Lab"}, Role{ID: "110"}, Role{ID: "120"})
	fake.AddMember("100", User{ID: "500", Username: "alice"}, "120")
	fake.AddChannels("100", Channel{ID: "10", Name: "Info"})
	fake.AddCode("ok", "ver", User{ID: "500", Username: "alice"})
	for name, d := range map[string]API{"disgo": disgo, "fake": fake} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			if id, err := d.BotUserID(ctx); err != nil || id != "1" {
				t.Errorf("bot %q %v", id, err)
			}
			if gs, err := d.Guilds(ctx); err != nil || len(gs) != 1 || gs[0].Name != "Lab" {
				t.Errorf("guilds %+v %v", gs, err)
			}
			if cs, err := d.Channels(ctx, "100"); err != nil || cs[0].Name != "Info" {
				t.Errorf("channels %+v %v", cs, err)
			}
			if ms, err := d.Members(ctx, "100", "400", 10); err != nil || len(ms) != 1 || ms[0].User.ID != "500" {
				t.Errorf("members %+v %v", ms, err)
			}
			if ms, err := d.SearchMembers(ctx, "100", "al", 10); err != nil || len(ms) != 1 {
				t.Errorf("search %+v %v", ms, err)
			}
			if id, err := d.ExchangeCode(ctx, "ok", "ver", ""); err != nil || id != "500" {
				t.Errorf("exchange %q %v", id, err)
			}
			if _, err := d.ExchangeCode(ctx, "bad", "ver", ""); !errors.Is(err, ErrInvalidGrant) {
				t.Errorf("bad code: %v", err)
			}
			_, guild := d.Guild(ctx, "404")
			_, member := d.Member(ctx, "100", "404")
			_, user := d.User(ctx, "404")
			for what, err := range map[string]error{"guild": guild, "member": member, "user": user,
				"add role": d.AddRole(ctx, "100", "404", "120", ""), "update": d.UpdateEvent(ctx, "100", "404", ScheduledEvent{}, true, "")} {
				if !errors.Is(err, ErrNotFound) {
					t.Errorf("unknown %s: %v", what, err)
				}
			}
			// What is already gone is not an error.
			if err := errors.Join(d.RemoveRole(ctx, "100", "500", "404", ""), d.RemoveRole(ctx, "100", "404", "120", ""),
				d.DeleteEvent(ctx, "100", "404", ""), d.LeaveGuild(ctx, "404")); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestDisgoErrors(t *testing.T) {
	d, _ := newDisgo(t)
	ctx := context.Background()
	if _, err := d.Guild(ctx, "404"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("404: %v", err)
	}
	if _, err := d.Guild(ctx, "abc"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("invalid id: %v", err)
	}
	cases := map[string]int{"403": http.StatusBadGateway, "500": http.StatusServiceUnavailable, "400": http.StatusBadGateway}
	for g, want := range cases {
		if _, err := d.Roles(ctx, g); problem.From(err).Status != want {
			t.Errorf("%s: %v", g, err)
		}
	}
	for _, call := range []func() error{
		func() error { _, err := d.Channels(ctx, "x"); return err },
		func() error { _, err := d.Roles(ctx, "x"); return err },
		func() error { _, err := d.Member(ctx, "x", "1"); return err },
		func() error { _, err := d.Members(ctx, "x", "", 1); return err },
		func() error { _, err := d.Members(ctx, "100", "x", 1); return err },
		func() error { _, err := d.SearchMembers(ctx, "x", "a", 1); return err },
		func() error { return d.AddRole(ctx, "100", "500", "x", "") },
		func() error { return d.AddRole(ctx, "x", "500", "1", "") },
		func() error { _, err := d.User(ctx, "x"); return err },
		func() error { _, err := d.CreateEvent(ctx, "x", ScheduledEvent{}, ""); return err },
		func() error { return d.UpdateEvent(ctx, "x", "1", ScheduledEvent{}, false, "") },
	} {
		if err := call(); !errors.Is(err, ErrNotFound) {
			t.Errorf("invalid ids must be not found: %v", err)
		}
	}
	if err := mapErr(context.Canceled); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := mapErr(errors.New("dial")); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatal(err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := d.Guilds(cancelled); err == nil {
		t.Fatal("cancelled")
	}
}

func TestDisgoWrites(t *testing.T) {
	d, f := newDisgo(t)
	ctx := context.Background()
	if err := d.AddRole(ctx, "100", "500", "120", "sync"); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][3]string{{"100", "500", "120"}, {"100", "500", "404"}, {"x", "1", "1"}, {"100", "500", "x"}} {
		if err := d.RemoveRole(ctx, args[0], args[1], args[2], "sync"); err != nil {
			t.Errorf("remove %v: %v", args, err)
		}
	}
	if err := errors.Join(d.LeaveGuild(ctx, "100"), d.LeaveGuild(ctx, "x")); err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 12, 5, 18, 0, 0, 0, time.UTC)
	e := ScheduledEvent{Name: "A", Description: "d", Location: "Lab", Start: start, End: start.Add(time.Hour)}
	id, err := d.CreateEvent(ctx, "100", e, "cal")
	if err != nil || id != "900" {
		t.Fatalf("create %s %v", id, err)
	}
	body := f.bodies["POST /guilds/100/scheduled-events"]
	if body["entity_type"] != float64(3) || body["privacy_level"] != float64(2) || body["scheduled_end_time"] == nil ||
		body["entity_metadata"].(map[string]any)["location"] != "Lab" {
		t.Fatalf("create body %v", body)
	}
	if err := d.UpdateEvent(ctx, "100", "900", e, false, "cal"); err != nil {
		t.Fatal(err)
	}
	if _, ok := f.bodies["PATCH /guilds/100/scheduled-events/900"]["scheduled_start_time"]; ok {
		t.Fatal("times must not be sent")
	}
	if err := d.UpdateEvent(ctx, "100", "900", e, true, "cal"); err != nil {
		t.Fatal(err)
	}
	if _, ok := f.bodies["PATCH /guilds/100/scheduled-events/900"]["scheduled_start_time"]; !ok {
		t.Fatal("times must be sent")
	}
	for _, id := range []string{"900", "404", "x"} {
		if err := d.DeleteEvent(ctx, "100", id, "cal"); err != nil {
			t.Errorf("delete %s: %v", id, err)
		}
	}
	if len(f.reasons) < 5 || f.reasons[0] != "sync" {
		t.Fatalf("reasons %v", f.reasons)
	}
}

func TestExchangeCode(t *testing.T) {
	d, f := newDisgo(t)
	ctx := context.Background()
	id, err := d.ExchangeCode(ctx, "ok", "ver", "https://x/cb")
	if err != nil || id != "500" || f.auth[len(f.auth)-1] != "Bearer utok" {
		t.Fatalf("exchange %s %v %v", id, err, f.auth)
	}
	if _, err := d.ExchangeCode(ctx, "bad", "ver", ""); !errors.Is(err, ErrInvalidGrant) {
		t.Fatal(err)
	}
	if _, err := d.ExchangeCode(ctx, "down", "ver", ""); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatal(err)
	}
	if _, err := d.ExchangeCode(ctx, "weird", "ver", ""); problem.From(err).Status != http.StatusBadGateway {
		t.Fatal(err)
	}
	d.baseURL = "http://127.0.0.1:1"
	if _, err := d.ExchangeCode(ctx, "ok", "ver", ""); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatal(err)
	}
}

func TestInstallURL(t *testing.T) {
	u, _ := url.Parse(InstallURL("42"))
	if q := u.Query(); q.Get("client_id") != "42" || q.Get("permissions") != "17601044415488" || q.Get("scope") != "bot" {
		t.Fatal(u)
	}
	if d := NewDisgo(Options{BotToken: "x"}); d.baseURL != "https://discord.com/api/v10" {
		t.Fatal(d.baseURL)
	}
}

func TestChannelType(t *testing.T) {
	cases := map[discord.ChannelType]string{
		discord.ChannelTypeGuildText:       ChannelText,
		discord.ChannelTypeGuildVoice:      ChannelVoice,
		discord.ChannelTypeGuildCategory:   ChannelCategory,
		discord.ChannelTypeGuildNews:       ChannelAnnouncement,
		discord.ChannelTypeGuildStageVoice: ChannelStage,
		discord.ChannelTypeGuildForum:      ChannelForum,
		discord.ChannelTypeDM:              ChannelOther,
		discord.ChannelTypeGuildMedia:      ChannelOther,
	}
	for in, want := range cases {
		if got := channelType(in); got != want {
			t.Errorf("%d: %s, want %s", in, got, want)
		}
	}
}
