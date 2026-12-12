package api_test

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/api"
	"github.com/Atelier-Epita/intranet/services/authz/internal/seed"
	"github.com/Atelier-Epita/intranet/services/authz/internal/testenv"
)

// client calls the API as a given principal.
type client struct {
	t      *testing.T
	h      http.Handler
	signer *principal.Signer
}

func (c client) do(p *principal.Principal, method, path string, body any) (int, map[string]any) {
	c.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, r)
	req.Header.Set("Content-Type", "application/json")
	if p != nil {
		tok, _ := c.signer.Sign(*p)
		req.Header.Set(principal.Header, tok)
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, req)
	out := map[string]any{}
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out
}

func setup(t *testing.T) (client, *testenv.Env) { return setupRole(t, "Membre") }

// setupRole starts the API with the given default role of users.
func setupRole(t *testing.T, defaultRole string) (client, *testenv.Env) {
	e := testenv.New(t, defaultRole)
	if err := seed.Run(testenv.As("authz", principal.KindService), e.Store, e.Roles, true); err != nil {
		t.Fatal(err)
	}
	seedKey := make([]byte, ed25519.SeedSize)
	_, _ = rand.Read(seedKey)
	signer, _ := principal.NewSigner(base64.StdEncoding.EncodeToString(seedKey))
	verifier, _ := principal.NewVerifier(signer.PublicKey())
	srv := httpx.New(config.Common{Service: "authz", Env: config.EnvTest}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	srv.Engine.Use(principal.Middleware(verifier))
	(&api.Handler{
		Authz: e.Authz, Roles: e.Roles, Keys: e.Keys, Store: e.Store, MFA: e.MFA,
		StepUp: api.StepUp{ACR: "passkey", MaxAge: 15 * time.Minute},
	}).Register(srv.Engine)
	return client{t: t, h: srv.Engine, signer: signer}, e
}

func items(out map[string]any) []any {
	v, _ := out["items"].([]any)
	return v
}

var (
	// admin has a fresh step-up: role, member and organisation writes require one.
	admin   = &principal.Principal{ID: seed.DevAdminID, Kind: principal.KindUser, ACR: "passkey", AuthTime: time.Now()}
	adminNS = &principal.Principal{ID: seed.DevAdminID, Kind: principal.KindUser}
	adminX  = &principal.Principal{ID: seed.DevAdminID, Kind: principal.KindUser, AdminMode: true}
	adminSU = &principal.Principal{ID: seed.DevAdminID, Kind: principal.KindUser, ACR: "passkey", AuthTime: time.Now()}
	member  = &principal.Principal{ID: "member-1", Kind: principal.KindUser}
	someKey = &principal.Principal{ID: "k", Kind: principal.KindAPIKey, OwnerKind: principal.OwnerUser, OwnerID: "member-1"}
)

func TestPublicAndSettings(t *testing.T) {
	c, _ := setup(t)
	code, out := c.do(nil, http.MethodGet, "/v1/public/settings", nil)
	if code != http.StatusOK || out["association_name"] != "L'Atelier" || len(out["sites"].([]any)) != 2 {
		t.Fatalf("public: %d %v", code, out)
	}
	if out["contact_email"] != "" || out["contact_email_image"] != "/v1/public/settings/contact-email.svg" {
		t.Fatalf("public email is not protected: %v", out)
	}
	image := httptest.NewRecorder()
	c.h.ServeHTTP(image, httptest.NewRequest(http.MethodGet, "/v1/public/settings/contact-email.svg", nil))
	if image.Code != http.StatusOK || image.Header().Get("Content-Type") != "image/svg+xml" ||
		!strings.Contains(image.Body.String(), "<path") || strings.Contains(image.Body.String(), seed.Organization.ContactEmail) {
		t.Fatalf("contact image: %d %s", image.Code, image.Header().Get("Content-Type"))
	}
	if image.Header().Get("Cache-Control") != "public, max-age=300" {
		t.Fatal("contact image must be cacheable")
	}
	for _, k := range []string{"legal_name", "rna", "siret", "address", "publication_director", "host_name", "host_address", "host_phone", "contact_email"} {
		if _, ok := out[k]; !ok {
			t.Errorf("public settings lack %s", k)
		}
	}
	if code, _ := c.do(nil, http.MethodGet, "/v1/authz/settings/organization", nil); code != http.StatusUnauthorized {
		t.Fatalf("anonymous: %d", code)
	}
	if code, out := c.do(member, http.MethodGet, "/v1/authz/settings/organization", nil); code != http.StatusOK || out["association_name"] == nil {
		t.Fatalf("organization: %d", code)
	}
	org := map[string]any{"association_name": "L'Atelier", "contact_email": "not-an-email"}
	if code, _ := c.do(admin, http.MethodPut, "/v1/authz/settings/organization", org); code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid email: %d", code)
	}
	org["contact_email"] = "bureau@example.org"
	if code, _ := c.do(member, http.MethodPut, "/v1/authz/settings/organization", org); code != http.StatusForbidden {
		t.Fatalf("member update: %d", code)
	}
	if code, out := c.do(admin, http.MethodPut, "/v1/authz/settings/organization", org); code != http.StatusOK || out["contact_email"] != "bureau@example.org" {
		t.Fatalf("update: %d %v", code, out)
	}
	if code, out := c.do(member, http.MethodGet, "/v1/public/settings", nil); code != http.StatusOK || out["contact_email"] != "" {
		t.Fatalf("authenticated public response leaked email: %d %v", code, out)
	}
	org["contact_email"] = ""
	if code, _ := c.do(admin, http.MethodPut, "/v1/authz/settings/organization", org); code != http.StatusOK {
		t.Fatalf("clear email: %d", code)
	}
	if code, _ := c.do(nil, http.MethodGet, "/v1/public/settings/contact-email.svg", nil); code != http.StatusNotFound {
		t.Fatalf("empty contact image: %d", code)
	}
	if code, _ := c.do(admin, http.MethodPut, "/v1/authz/settings/sites/lyon", map[string]any{"name": "Lyon"}); code != http.StatusOK {
		t.Fatalf("put site: %d", code)
	}
	if code, _ := c.do(admin, http.MethodPut, "/v1/authz/settings/sites/Bad!", map[string]any{"name": "x"}); code != http.StatusUnprocessableEntity {
		t.Fatalf("bad slug: %d", code)
	}
	if code, out := c.do(member, http.MethodGet, "/v1/authz/settings/sites?limit=2", nil); code != http.StatusOK || len(items(out)) != 2 || out["next_cursor"] == nil {
		t.Fatalf("sites page: %d %v", code, out)
	}
	if code, _ := c.do(member, http.MethodGet, "/v1/authz/settings/sites/lyon", nil); code != http.StatusOK {
		t.Fatalf("get site: %d", code)
	}
	if code, _ := c.do(admin, http.MethodDelete, "/v1/authz/settings/sites/lyon", nil); code != http.StatusNoContent {
		t.Fatalf("delete site: %d", code)
	}
	for _, path := range []string{"/v1/authz/settings/sites/lyon"} {
		if code, _ := c.do(member, http.MethodGet, path, nil); code != http.StatusNotFound {
			t.Fatalf("deleted site: %d", code)
		}
		if code, _ := c.do(admin, http.MethodDelete, path, nil); code != http.StatusNotFound {
			t.Fatalf("delete missing site: %d", code)
		}
	}
}

func TestPermissionsAndLogins(t *testing.T) {
	c, _ := setup(t)
	code, out := c.do(member, http.MethodGet, "/v1/authz/permissions?scope=global&limit=5", nil)
	if code != http.StatusOK || len(items(out)) != 5 || out["next_cursor"] == nil {
		t.Fatalf("permissions: %d %v", code, out)
	}
	code, out = c.do(member, http.MethodGet, "/v1/authz/permissions?limit=200&cursor="+out["next_cursor"].(string)+"&service=finance", nil)
	if code != http.StatusOK || len(items(out)) == 0 {
		t.Fatalf("permissions page 2: %d", code)
	}
	if code, _ := c.do(member, http.MethodGet, "/v1/authz/permissions?limit=x", nil); code != http.StatusBadRequest {
		t.Fatalf("bad limit: %d", code)
	}
	code, out = c.do(member, http.MethodGet, "/v1/authz/me/permissions", nil)
	if code != http.StatusOK || out["can_admin_mode"] != false || len(out["permissions"].([]any)) == 0 {
		t.Fatalf("my permissions: %d %v", code, out)
	}
	if code, _ := c.do(member, http.MethodGet, "/v1/authz/me/logins", nil); code != http.StatusOK {
		t.Fatalf("my logins: %d", code)
	}
	if code, _ := c.do(someKey, http.MethodGet, "/v1/authz/me/logins", nil); code != http.StatusForbidden {
		t.Fatalf("key logins: %d", code)
	}
	if code, out := c.do(adminNS, http.MethodPost, "/v1/authz/roles", map[string]any{"name": "X"}); code != http.StatusForbidden || out["code"] != "step_up_required" {
		t.Fatalf("role create without step-up: %d %v", code, out)
	}
	if code, _ := c.do(adminNS, http.MethodGet, "/v1/authz/logins?user_id=x", nil); code != http.StatusOK {
		t.Fatalf("logins read needs no step-up: %d", code)
	}
	if code, _ := c.do(adminSU, http.MethodGet, "/v1/authz/logins?user_id=x", nil); code != http.StatusOK {
		t.Fatalf("logins: %d", code)
	}
	if code, _ := c.do(member, http.MethodGet, "/v1/authz/me/assignments", nil); code != http.StatusOK {
		t.Fatalf("my assignments: %d", code)
	}
	if code, out := c.do(admin, http.MethodGet, "/v1/authz/me/assignments", nil); code != http.StatusOK || len(items(out)) != 1 {
		t.Fatalf("admin assignments: %d %v", code, out)
	}
	if code, out := c.do(admin, http.MethodGet, "/v1/authz/assignments?subject_kind=user&subject_id="+seed.DevAdminID, nil); code != http.StatusOK || len(items(out)) != 1 {
		t.Fatalf("assignments: %d %v", code, out)
	}
	if code, _ := c.do(member, http.MethodGet, "/v1/authz/assignments", nil); code != http.StatusForbidden {
		t.Fatalf("member assignments: %d", code)
	}
}
