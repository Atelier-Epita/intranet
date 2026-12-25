package clients

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
)

type recorded struct {
	method, uri, token, body string
}

func server(t *testing.T, reply string) (string, *[]recorded) {
	t.Helper()
	var calls []recorded
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		calls = append(calls, recorded{r.Method, r.RequestURI, r.Header.Get(principal.Header), string(b)})
		_, _ = io.WriteString(w, reply)
	}))
	t.Cleanup(s.Close)
	return s.URL, &calls
}

func TestAuthz(t *testing.T) {
	url, calls := server(t, `{"items":[{"id":"R1","name":"Manager","scope":"project","project_id":"P1"}],"id":"R2","scope":"project","project_id":"P1"}`)
	signer, err := principal.NewSigner(base64.StdEncoding.EncodeToString(make([]byte, ed25519.SeedSize)))
	if err != nil {
		t.Fatal(err)
	}
	a, ctx := NewAuthz(url, signer), testkit.As("u")
	if roles, err := a.ProjectRoles(ctx, "paris", "P1"); err != nil || len(roles) != 1 || roles[0].ID != "R1" {
		t.Fatalf("roles %v %v", roles, err)
	}
	if r, err := a.CreateProjectRole(ctx, "paris", "P1", RoleInput{Name: "X", Grants: []Grant{{Permission: "p", Resource: "r"}}}); err != nil || r.ID != "R2" {
		t.Fatalf("create %v %v", r, err)
	}
	if err := a.AssignProjectRole(ctx, "paris", "P1", "R1", []string{"u1"}); err != nil {
		t.Fatal(err)
	}
	if err := a.DeleteProjectRole(ctx, "paris", "P1", "R1"); err != nil {
		t.Fatal(err)
	}
	if r, err := a.Role(ctx, "R2"); err != nil || r.ProjectID != "P1" {
		t.Fatalf("role %v %v", r, err)
	}
	for i, want := range []recorded{
		{http.MethodGet, "/v1/authz/projects/P1/roles?site=paris&limit=200", "", ""},
		{http.MethodPost, "/v1/authz/projects/P1/roles?site=paris", "", `{"name":"X","grants":[{"permission":"p","resource":"r"}]}`},
		{http.MethodPost, "/v1/authz/projects/P1/roles/R1/assignments?site=paris", "", `{"subjects":[{"kind":"user","id":"u1"}]}`},
		{http.MethodDelete, "/v1/authz/projects/P1/roles/R1?site=paris", "", ""},
		{http.MethodGet, "/v1/authz/roles/R2", "", ""},
	} {
		got := (*calls)[i]
		want.token = got.token
		if got != want {
			t.Errorf("call %d: %+v, want %+v", i, got, want)
		}
	}
	// Roles are managed with the service identity, not the one of the user.
	verifier, err := principal.NewVerifier(signer.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	if p, err := verifier.Verify((*calls)[0].token); err != nil || p.Kind != principal.KindService || p.ID != "projects" {
		t.Fatalf("service principal %+v %v", p, err)
	}
}

func TestRevokeProjectKeys(t *testing.T) {
	var calls []string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.RequestURI)
		switch {
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/authz/projects/P1/api-keys/K1":
			w.WriteHeader(http.StatusNotFound) // revoked meanwhile
		case r.Method == http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		case r.URL.Query().Get("cursor") == "":
			_, _ = io.WriteString(w, `{"items":[{"id":"K1"},{"id":"K2","revoked_at":"2026-01-01T00:00:00Z"}],"next_cursor":"n 1"}`)
		default:
			_, _ = io.WriteString(w, `{"items":[{"id":"K3"}]}`)
		}
	}))
	t.Cleanup(s.Close)
	signer, err := principal.NewSigner(base64.StdEncoding.EncodeToString(make([]byte, ed25519.SeedSize)))
	if err != nil {
		t.Fatal(err)
	}
	if err := NewAuthz(s.URL, signer).RevokeProjectKeys(testkit.As("u"), "paris", "P1"); err != nil {
		t.Fatal(err)
	}
	if want := []string{
		"GET /v1/authz/projects/P1/api-keys?site=paris&limit=200",
		"DELETE /v1/authz/projects/P1/api-keys/K1?site=paris",
		"GET /v1/authz/projects/P1/api-keys?site=paris&limit=200&cursor=n+1",
		"DELETE /v1/authz/projects/P1/api-keys/K3?site=paris",
	}; !slices.Equal(calls, want) {
		t.Fatalf("calls %q", calls)
	}
}

func TestInventory(t *testing.T) {
	reply, _ := json.Marshal(Costs{ProjectID: "P", Currency: "EUR", Total: 1.5, Lines: []CostLine{{ItemID: "I", Cost: new(1.5)}}})
	url, calls := server(t, string(reply))
	c, err := NewInventory(url).ProjectCosts(testkit.As("u"), "P 1")
	if err != nil || c.Total != 1.5 || len(c.Lines) != 1 {
		t.Fatalf("costs %+v %v", c, err)
	}
	if got := (*calls)[0]; got.token != "token-u" || got.uri != "/v1/inventory/projects/P%201/costs" {
		t.Fatalf("call %+v", got)
	}
}
