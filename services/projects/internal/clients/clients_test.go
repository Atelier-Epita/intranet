package clients

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

type recorded struct {
	method, path, query, token, body string
}

func server(t *testing.T, status int, reply string) (*httptest.Server, *[]recorded) {
	t.Helper()
	var calls []recorded
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		calls = append(calls, recorded{r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Get(principal.Header), string(b)})
		w.WriteHeader(status)
		_, _ = w.Write([]byte(reply))
	}))
	t.Cleanup(s.Close)
	return s, &calls
}

func signer(t *testing.T) (*principal.Signer, *principal.Verifier) {
	s, err := principal.NewSigner(base64.StdEncoding.EncodeToString(make([]byte, ed25519.SeedSize)))
	if err != nil {
		t.Fatal(err)
	}
	v, err := principal.NewVerifier(s.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	return s, v
}

func TestAuthz(t *testing.T) {
	srv, calls := server(t, http.StatusOK, `{"items":[{"id":"R1","name":"Manager","scope":"project","project_id":"P1"}],"id":"R2","scope":"project","project_id":"P1"}`)
	s, v := signer(t)
	a := &Authz{BaseURL: srv.URL + "/", HTTP: NewHTTP(time.Second), Signer: s}
	ctx := principal.WithContext(context.Background(), principal.Principal{ID: "u", Kind: principal.KindUser, RequestID: "rid"})
	roles, err := a.ProjectRoles(ctx, "paris", "P1")
	if err != nil || len(roles) != 1 || roles[0].ID != "R1" {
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
	c := *calls
	if c[0].path != "/v1/authz/projects/P1/roles" || c[0].query != "site=paris&limit=200" || c[1].method != http.MethodPost ||
		c[2].path != "/v1/authz/projects/P1/roles/R1/assignments" || c[3].method != http.MethodDelete || c[4].path != "/v1/authz/roles/R2" {
		t.Fatalf("calls %+v", c)
	}
	var body struct {
		Subjects []map[string]string `json:"subjects"`
	}
	if err := json.Unmarshal([]byte(c[2].body), &body); err != nil || body.Subjects[0]["kind"] != "user" {
		t.Fatalf("assign body %s", c[2].body)
	}
	p, err := v.Verify(c[0].token)
	if err != nil || p.Kind != principal.KindService || p.ID != ServiceID || p.RequestID != "rid" {
		t.Fatalf("service principal %+v %v", p, err)
	}
}

func TestStatuses(t *testing.T) {
	s, _ := signer(t)
	for status, check := range map[int]func(error) bool{
		http.StatusNotFound:            func(err error) bool { return errors.Is(err, ErrNotFound) },
		http.StatusForbidden:           func(err error) bool { return errors.Is(err, ErrForbidden) },
		http.StatusServiceUnavailable:  func(err error) bool { return problem.From(err).Status == http.StatusServiceUnavailable },
		http.StatusUnprocessableEntity: func(err error) bool { return problem.From(err).Status == http.StatusBadGateway },
	} {
		srv, _ := server(t, status, `{}`)
		a := &Authz{BaseURL: srv.URL, HTTP: NewHTTP(time.Second), Signer: s}
		if _, err := a.Role(context.Background(), "R"); !check(err) {
			t.Errorf("status %d: %v", status, err)
		}
	}
	srv, _ := server(t, http.StatusOK, `not json`)
	inv := &Inventory{BaseURL: srv.URL, HTTP: NewHTTP(time.Second)}
	if _, err := inv.ProjectCosts(context.Background(), "P"); problem.From(err).Status != http.StatusBadGateway {
		t.Fatalf("invalid body %v", err)
	}
	down := &Inventory{BaseURL: "http://127.0.0.1:1", HTTP: NewHTTP(time.Second)}
	if _, err := down.ProjectCosts(context.Background(), "P"); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("down %v", err)
	}
	bad := &Authz{BaseURL: "http://\x00", HTTP: NewHTTP(time.Second), Signer: s}
	if _, err := bad.Role(context.Background(), "R"); err == nil {
		t.Fatal("bad url accepted")
	}
	if err := call(context.Background(), NewHTTP(time.Second), "x", http.MethodPost, srv.URL, "", make(chan int), nil); err == nil {
		t.Fatal("unmarshalable body accepted")
	}
}

func TestInventory(t *testing.T) {
	srv, calls := server(t, http.StatusOK, `{"project_id":"P","currency":"EUR","total":1.5,"lines":[{"item_id":"I","cost":1.5}]}`)
	inv := &Inventory{BaseURL: srv.URL, HTTP: NewHTTP(time.Second)}
	ctx := principal.WithToken(context.Background(), "tok")
	c, err := inv.ProjectCosts(ctx, "P 1")
	if err != nil || c.Total != 1.5 || len(c.Lines) != 1 {
		t.Fatalf("costs %+v %v", c, err)
	}
	if got := (*calls)[0]; got.token != "tok" || !strings.HasSuffix(got.path, "/projects/P 1/costs") {
		t.Fatalf("call %+v", got)
	}
}
