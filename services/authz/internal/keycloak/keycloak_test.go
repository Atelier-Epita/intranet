package keycloak

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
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

type fakeStore struct {
	roles   []model.Role
	assigns []model.Assignment
	logins  []model.Login
	mark    time.Time
	err     error
}

func (f *fakeStore) MappedRoles(context.Context) ([]model.Role, error) { return f.roles, f.err }
func (f *fakeStore) FindAssignments(context.Context, store.AssignmentFilter) ([]model.Assignment, error) {
	return f.assigns, nil
}
func (f *fakeStore) AddLogin(_ context.Context, l model.Login) error {
	f.logins = append(f.logins, l)
	return nil
}
func (f *fakeStore) Watermark(context.Context, string) (time.Time, error) { return f.mark, f.err }
func (f *fakeStore) SetWatermark(_ context.Context, _ string, t time.Time) error {
	f.mark = t
	return nil
}

type fakeAssigner struct{ assigned, removed []roles.Subject }

func (f *fakeAssigner) Assign(_ context.Context, _ string, s []roles.Subject, src model.Source) ([]model.Assignment, error) {
	if src != model.SourceKeycloak {
		return nil, errors.New("wrong source")
	}
	f.assigned = append(f.assigned, s...)
	return nil, nil
}

func (f *fakeAssigner) Unassign(_ context.Context, _ string, s []roles.Subject, _ model.Source) (int, error) {
	f.removed = append(f.removed, s...)
	return len(s), nil
}

func TestSync(t *testing.T) {
	now := time.Now()
	srv := fakeKeycloak(t, 250, []Event{
		{ID: "e1", Time: now.UnixMilli(), Type: "LOGIN", UserID: "u1"},
		{Time: now.Add(-time.Minute).UnixMilli(), Type: "LOGIN_ERROR", Error: "invalid_user_credentials"},
	})
	st := &fakeStore{
		roles: []model.Role{{ID: "r", KeycloakRole: "intranet-admin"}},
		assigns: []model.Assignment{
			{RoleID: "r", SubjectID: "u000", Source: model.SourceManual},
			{RoleID: "r", SubjectID: "gone", Source: model.SourceKeycloak},
			{RoleID: "r", SubjectID: "manual", Source: model.SourceManual},
		},
	}
	as := &fakeAssigner{}
	s := &Sync{Source: New(Config{URL: srv.URL, Realm: "atelier", ClientID: "c", ClientSecret: "s"}), Store: st, Assigner: as,
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Logins: true}
	ctx := context.Background()
	if err := s.SyncRoles(ctx); err != nil {
		t.Fatal(err)
	}
	if len(as.assigned) != 249 || len(as.removed) != 1 || as.removed[0].ID != "gone" {
		t.Fatalf("sync roles: %d %+v", len(as.assigned), as.removed)
	}
	if err := s.SyncLogins(ctx); err != nil || len(st.logins) != 2 || st.logins[1].Outcome != model.LoginFailure ||
		st.logins[0].EventID != "keycloak:e1" || st.mark.UnixMilli() != now.UnixMilli() {
		t.Fatalf("sync logins: %v %+v", err, st.logins)
	}
	st.roles = []model.Role{{ID: "r", KeycloakRole: "missing"}}
	if err := s.SyncRoles(ctx); err == nil {
		t.Fatal("keycloak error must surface")
	}
	st.err = errors.New("down")
	if s.SyncRoles(ctx) == nil || s.SyncLogins(ctx) == nil {
		t.Fatal("store errors must surface")
	}
	run, cancel := context.WithCancel(ctx)
	cancel()
	if err := s.Run(run, time.Hour); err != nil {
		t.Fatal(err)
	}
	if len(chunks(make([]roles.Subject, 450))) != 3 {
		t.Fatal("chunks")
	}
}
