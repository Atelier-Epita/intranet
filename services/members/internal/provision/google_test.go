package provision

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	admin "google.golang.org/api/admin/directory/v1"
	"google.golang.org/api/option"
)

type fakeDirectoryAPI struct {
	users map[string]*admin.User
	fail  bool
}

func (f *fakeDirectoryAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if f.fail {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	key := strings.TrimPrefix(r.URL.Path, "/admin/directory/v1/users")
	key = strings.TrimPrefix(key, "/")
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodPost:
		var u admin.User
		_ = json.NewDecoder(r.Body).Decode(&u)
		if f.users[u.PrimaryEmail] != nil {
			w.WriteHeader(http.StatusConflict)
			_, _ = io.WriteString(w, `{"error":{"code":409,"message":"Entity already exists."}}`)
			return
		}
		u.Id = "g-" + u.PrimaryEmail
		f.users[u.PrimaryEmail] = &u
		_ = json.NewEncoder(w).Encode(u)
	case http.MethodGet, http.MethodPut:
		u := f.users[key]
		if u == nil {
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"error":{"code":404,"message":"Resource Not Found"}}`)
			return
		}
		if r.Method == http.MethodPut {
			var p map[string]any
			_ = json.NewDecoder(r.Body).Decode(&p)
			u.Suspended, _ = p["suspended"].(bool)
		}
		_ = json.NewEncoder(w).Encode(u)
	}
}

func TestGoogle(t *testing.T) {
	f := &fakeDirectoryAPI{users: map[string]*admin.User{}}
	srv := httptest.NewServer(f)
	defer srv.Close()
	ctx := context.Background()
	g, err := NewGoogleWithOptions(ctx, option.WithEndpoint(srv.URL+"/"), option.WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := g.Exists(ctx, "a@x.fr"); ok || err != nil {
		t.Fatalf("exists: %v %v", ok, err)
	}
	id, err := g.CreateUser(ctx, NewUser{Email: "a@x.fr", FirstName: "A", LastName: "B", Password: NewPassword()})
	if err != nil || id != "g-a@x.fr" || !f.users["a@x.fr"].ChangePasswordAtNextLogin {
		t.Fatalf("create: %v %s", err, id)
	}
	if again, err := g.CreateUser(ctx, NewUser{Email: "a@x.fr"}); err != nil || again != id {
		t.Fatalf("idempotent: %v %s", err, again)
	}
	if ok, _ := g.Exists(ctx, "a@x.fr"); !ok {
		t.Fatal("exists after create")
	}
	if err := g.SetSuspended(ctx, "a@x.fr", true); err != nil || !f.users["a@x.fr"].Suspended {
		t.Fatalf("suspend: %v", err)
	}
	if err := g.SetSuspended(ctx, "a@x.fr", false); err != nil || f.users["a@x.fr"].Suspended {
		t.Fatalf("unsuspend: %v", err)
	}
	f.fail = true
	if _, err := g.Exists(ctx, "a@x.fr"); err == nil {
		t.Fatal("exists error")
	}
	if _, err := g.CreateUser(ctx, NewUser{Email: "b@x.fr"}); err == nil {
		t.Fatal("create error")
	}
	if err := g.SetSuspended(ctx, "a@x.fr", true); err == nil {
		t.Fatal("suspend error")
	}
	if _, err := NewGoogle(ctx, filepath.Join(t.TempDir(), "missing.json"), "admin@x.fr"); err == nil {
		t.Fatal("missing key file")
	}
	bad := filepath.Join(t.TempDir(), "sa.json")
	_ = os.WriteFile(bad, []byte("{}"), 0o600)
	if _, err := NewGoogle(ctx, bad, "admin@x.fr"); err == nil {
		t.Fatal("invalid key file")
	}
}

func TestFakesAndHelpers(t *testing.T) {
	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	if !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(NewUUID()) {
		t.Fatal("uuid format")
	}
	if a, b := NewPassword(), NewPassword(); len(a) < 20 || a == b {
		t.Fatal("password")
	}
	w := FakeWorkspace{Log: log}
	if ok, _ := w.Exists(ctx, "a"); ok {
		t.Fatal("fake exists")
	}
	if id, err := w.CreateUser(ctx, NewUser{}); err != nil || id == "" || w.SetSuspended(ctx, "a", true) != nil {
		t.Fatal("fake workspace")
	}
	d := FakeDirectory{Log: log, Domain: "x.fr"}
	id, err := d.CreateUser(ctx, NewUser{})
	if err != nil || id == "" || d.LinkGoogle(ctx, id, "g", "e") != nil || d.SetEnabled(ctx, id, false) != nil || d.DeleteUser(ctx, id) != nil {
		t.Fatal("fake directory")
	}
	if u, err := d.GetUser(ctx, DevAdminID); err != nil || u.Email != "admin@x.fr" {
		t.Fatal("dev admin")
	}
	if _, err := d.GetUser(ctx, id); !errors.Is(err, ErrNotFound) {
		t.Fatal("unknown user")
	}
}
