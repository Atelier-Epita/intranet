package provision

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeKeycloak mimics the Keycloak admin API for one realm.
type fakeKeycloak struct {
	users     map[string]kcUser
	tokens    int
	failToken bool
	status    int // forced status for admin calls when non-zero
}

func (f *fakeKeycloak) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/realms/atl/protocol/openid-connect/token" {
		if f.failToken || r.FormValue("client_secret") != "s3cret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		f.tokens++
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok", "expires_in": 300})
		return
	}
	if r.Header.Get("Authorization") != "Bearer tok" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if f.status != 0 {
		w.WriteHeader(f.status)
		return
	}
	p := strings.TrimPrefix(r.URL.Path, "/admin/realms/atl/users")
	id := strings.Split(strings.TrimPrefix(p, "/"), "/")[0]
	switch {
	case r.Method == http.MethodPost && p == "":
		var u kcUser
		_ = json.NewDecoder(r.Body).Decode(&u)
		for _, x := range f.users {
			if x.Username == u.Username {
				w.WriteHeader(http.StatusConflict)
				return
			}
		}
		u.ID = "kc-" + u.Username
		f.users[u.ID] = u
		w.Header().Set("Location", "http://kc/admin/realms/atl/users/"+u.ID)
		w.WriteHeader(http.StatusCreated)
	case r.Method == http.MethodGet && p == "":
		var out []kcUser
		for _, x := range f.users {
			if x.Username == r.URL.Query().Get("username") {
				out = append(out, x)
			}
		}
		_ = json.NewEncoder(w).Encode(out)
	case strings.HasSuffix(p, "/federated-identity/google"):
		w.WriteHeader(http.StatusNoContent)
	case f.users[id].ID == "":
		w.WriteHeader(http.StatusNotFound)
	case r.Method == http.MethodGet:
		_ = json.NewEncoder(w).Encode(f.users[id])
	case r.Method == http.MethodPut:
		var u kcUser
		_ = json.NewDecoder(r.Body).Decode(&u)
		x := f.users[id]
		x.Enabled = u.Enabled
		f.users[id] = x
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodDelete:
		delete(f.users, id)
		w.WriteHeader(http.StatusNoContent)
	}
}

func TestKeycloak(t *testing.T) {
	f := &fakeKeycloak{users: map[string]kcUser{}}
	srv := httptest.NewServer(f)
	defer srv.Close()
	k := NewKeycloak(srv.URL+"/", "atl", "members", "s3cret", "google")
	ctx := context.Background()
	nu := NewUser{Email: "a.b@x.fr", FirstName: "A", LastName: "B"}
	id, err := k.CreateUser(ctx, nu)
	if err != nil || id != "kc-a.b@x.fr" {
		t.Fatalf("create: %v %s", err, id)
	}
	if again, err := k.CreateUser(ctx, nu); err != nil || again != id {
		t.Fatalf("idempotent create: %v %s", err, again)
	}
	if err := k.LinkGoogle(ctx, id, "g1", nu.Email); err != nil {
		t.Fatal(err)
	}
	if err := k.SetEnabled(ctx, id, false); err != nil || *f.users[id].Enabled {
		t.Fatalf("disable: %v", err)
	}
	u, err := k.GetUser(ctx, id)
	if err != nil || u.FirstName != "A" || u.Email != nu.Email {
		t.Fatalf("get: %v %+v", err, u)
	}
	if err := k.DeleteUser(ctx, id); err != nil {
		t.Fatal(err)
	}
	if err := k.DeleteUser(ctx, id); err != nil {
		t.Fatalf("delete missing: %v", err)
	}
	if _, err := k.GetUser(ctx, id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("get missing: %v", err)
	}
	if err := k.SetEnabled(ctx, id, true); err == nil {
		t.Fatal("enable missing user")
	}
	if f.tokens != 1 {
		t.Fatalf("token must be cached, fetched %d times", f.tokens)
	}
	f.status = http.StatusInternalServerError
	if _, err := k.CreateUser(ctx, NewUser{Email: "z"}); err == nil {
		t.Fatal("create error")
	}
	if err := k.LinkGoogle(ctx, "x", "g", "e"); err == nil {
		t.Fatal("link error")
	}
	if err := k.DeleteUser(ctx, "x"); err == nil {
		t.Fatal("delete error")
	}
	if _, err := k.GetUser(ctx, "x"); err == nil {
		t.Fatal("get error")
	}
	f.status = http.StatusConflict
	if _, err := k.CreateUser(ctx, NewUser{Email: "z"}); err == nil {
		t.Fatal("conflict without user must fail")
	}
	bad := NewKeycloak(srv.URL, "atl", "members", "wrong", "google")
	if _, err := bad.GetUser(ctx, "x"); err == nil {
		t.Fatal("token error")
	}
	down := NewKeycloak("http://127.0.0.1:1", "atl", "members", "s3cret", "google")
	if err := down.SetEnabled(ctx, "x", true); err == nil {
		t.Fatal("unreachable")
	}
}
