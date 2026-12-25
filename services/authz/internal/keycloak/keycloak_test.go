package keycloak

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
	"github.com/Atelier-Epita/intranet/services/authz/internal/testenv"
)

// fakeKeycloak serves the token, role members and events endpoints.
func fakeKeycloak(t *testing.T, members int, events []Event) *httptest.Server {
	mux := http.NewServeMux()
	tokens := 0
	mux.HandleFunc("POST /realms/atelier/protocol/openid-connect/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.Form.Get("client_secret") != "s" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		tokens++
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok", "expires_in": 300})
	})
	mux.HandleFunc("GET /admin/realms/atelier/roles/intranet-admin/users", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		first, _ := strconv.Atoi(r.URL.Query().Get("first"))
		var out []map[string]string
		for i := first; i < min(members, first+pageSize); i++ {
			out = append(out, map[string]string{"id": fmt.Sprintf("u%03d", i)})
		}
		_ = json.NewEncoder(w).Encode(out)
	})
	mux.HandleFunc("GET /admin/realms/atelier/events", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(events)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestClient(t *testing.T) {
	now := time.Now()
	evs := []Event{{ID: "e1", Time: now.UnixMilli(), Type: "LOGIN", UserID: "u1"}, {Time: now.Add(-48 * time.Hour).UnixMilli()}}
	srv := fakeKeycloak(t, 150, evs)
	c := New(Config{URL: srv.URL + "/", Realm: "atelier", ClientID: "c", ClientSecret: "s"})
	ctx := context.Background()
	ids, err := c.RoleMembers(ctx, "intranet-admin")
	if err != nil || len(ids) != 150 || ids[149] != "u149" {
		t.Fatalf("members: %d %v", len(ids), err)
	}
	got, err := c.LoginEvents(ctx, now.Add(-time.Hour))
	if err != nil || len(got) != 1 || got[0].ID != "e1" {
		t.Fatalf("events: %+v %v", got, err)
	}
	if _, err := c.RoleMembers(ctx, "unknown"); err == nil {
		t.Fatal("404 must fail")
	}
	bad := New(Config{URL: srv.URL, Realm: "atelier", ClientID: "c", ClientSecret: "wrong"})
	if _, err := bad.RoleMembers(ctx, "intranet-admin"); err == nil {
		t.Fatal("bad credentials must fail")
	}
	if _, err := New(Config{URL: "http://127.0.0.1:1", Realm: "x"}).RoleMembers(ctx, "r"); err == nil {
		t.Fatal("unreachable must fail")
	}
}

func TestClientRoleMembers(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /realms/atelier/protocol/openid-connect/token", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok", "expires_in": 300})
	})
	mux.HandleFunc("GET /admin/realms/atelier/clients", func(w http.ResponseWriter, r *http.Request) {
		var out []map[string]string
		if r.URL.Query().Get("clientId") == "intranet" {
			out = append(out, map[string]string{"id": "uuid-1"})
		}
		_ = json.NewEncoder(w).Encode(out)
	})
	mux.HandleFunc("GET /admin/realms/atelier/clients/uuid-1/roles/intranet-admin/users", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode([]map[string]string{{"id": "u1"}})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	ctx := context.Background()

	c := New(Config{URL: srv.URL, Realm: "atelier", ClientID: "c", ClientSecret: "s", RoleClient: "intranet"})
	ids, err := c.RoleMembers(ctx, "intranet-admin")
	if err != nil || len(ids) != 1 || ids[0] != "u1" {
		t.Fatalf("members: %v %v", ids, err)
	}
	missing := New(Config{URL: srv.URL, Realm: "atelier", ClientID: "c", ClientSecret: "s", RoleClient: "nope"})
	if _, err := missing.RoleMembers(ctx, "intranet-admin"); err == nil {
		t.Fatal("unknown client must fail")
	}
}

func TestSync(t *testing.T) {
	now := time.Now()
	srv := fakeKeycloak(t, 250, []Event{
		{ID: "e1", Time: now.UnixMilli(), Type: "LOGIN", UserID: "u1"},
		{Time: now.Add(-time.Minute).UnixMilli(), Type: "LOGIN_ERROR", Error: "invalid_user_credentials"},
	})
	e := testenv.New(t, "")
	s := &Sync{Source: New(Config{URL: srv.URL, Realm: "atelier", ClientID: "c", ClientSecret: "s"}), Store: e.Store, Roles: e.Roles,
		Log: e.Log, Logins: true}
	ctx := testenv.Admin()
	mapped, err := e.Roles.Create(ctx, roles.Input{Name: "Admin", KeycloakRole: "intranet-admin"}, false)
	if err != nil {
		t.Fatal(err)
	}
	assign := func(src model.Source, ids ...string) {
		for _, id := range ids {
			if _, err := e.Roles.Assign(ctx, mapped.ID, []roles.Subject{{Kind: model.SubjectUser, ID: id}}, src); err != nil {
				t.Fatal(err)
			}
		}
	}
	assign(model.SourceManual, "u000", "manual")
	assign(model.SourceKeycloak, "gone")
	if err := s.SyncRoles(ctx); err != nil {
		t.Fatal(err)
	}
	as, err := e.Store.FindAssignments(ctx, store.AssignmentFilter{RoleID: mapped.ID})
	sources := map[string]model.Source{}
	for _, a := range as {
		sources[a.SubjectID] = a.Source
	}
	if err != nil || len(as) != 251 || sources["gone"] != "" || sources["manual"] != model.SourceManual ||
		sources["u000"] != model.SourceManual || sources["u249"] != model.SourceKeycloak {
		t.Fatalf("sync roles: %d %v", len(as), err)
	}

	for range 2 { // importing the same events twice stores them once
		if err := s.SyncLogins(ctx); err != nil {
			t.Fatal(err)
		}
	}
	logins, err := e.Store.ListLogins(ctx, "", "", 10)
	if err != nil || len(logins) != 2 || logins[0].EventID != "keycloak:e1" || logins[1].Outcome != model.LoginFailure {
		t.Fatalf("sync logins: %v %+v", err, logins)
	}
	if mark, _ := e.Store.Watermark(ctx, watermark); mark.UnixMilli() != now.UnixMilli() {
		t.Fatalf("watermark: %v", mark)
	}

	// The seeded super administrator role is missing from an older realm: the other roles still follow Keycloak.
	if _, err := e.Roles.Create(ctx, roles.Input{Name: "Absent", KeycloakRole: "unknown"}, false); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Second", "Third"} {
		r, err := e.Roles.Create(ctx, roles.Input{Name: name, KeycloakRole: "intranet-admin"}, false)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.SyncRoles(ctx); err == nil {
			t.Fatal("the missing role must be reported")
		}
		if as, err := e.Store.FindAssignments(ctx, store.AssignmentFilter{RoleID: r.ID}); err != nil || len(as) != 250 {
			t.Fatalf("%s: %d members, %v", name, len(as), err)
		}
	}

	missing := "missing"
	if _, err := e.Roles.Update(ctx, mapped.ID, roles.Patch{KeycloakRole: &missing}); err != nil {
		t.Fatal(err)
	}
	if err := s.SyncRoles(ctx); err == nil {
		t.Fatal("keycloak error must surface")
	}
	run, cancel := context.WithCancel(ctx)
	cancel()
	if err := s.Run(run, time.Hour); err != nil {
		t.Fatal(err)
	}
}
