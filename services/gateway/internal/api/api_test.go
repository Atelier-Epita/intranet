package api_test

import (
	"net/http"
	"strings"
	"testing"

	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/api"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/config"
)

func TestDevLoginSession(t *testing.T) {
	e := newEnv(t, nil)
	e.authz.Permissions, e.authz.CanAdminMode = []string{"members.member.read"}, true

	if c := decode[api.AuthConfig](t, e.do(http.MethodGet, "/v1/auth/config", "", nil)); !c.DevLogin || !c.OIDC {
		t.Fatalf("config: %+v", c)
	}
	if w := e.do(http.MethodGet, "/v1/auth/me", "", nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("me without session: %d", w.Code)
	}
	w := e.do(http.MethodPost, "/v1/auth/dev-login", `{"username":"admin","password":"nope"}`, nil)
	if p := decode[problem.Problem](t, w); w.Code != http.StatusUnauthorized || p.Code != "invalid_credentials" {
		t.Fatalf("bad password: %d %+v", w.Code, p)
	}
	w = e.do(http.MethodPost, "/v1/auth/dev-login", `{"username":"admin","password":"admin"}`, nil)
	ck := w.Result().Cookies()
	if w.Code != http.StatusNoContent || len(ck) != 1 || !ck[0].HttpOnly || ck[0].Secure ||
		ck[0].SameSite != http.SameSiteLaxMode || ck[0].Path != "/" || len(ck[0].Value) != 43 {
		t.Fatalf("dev login: %d %+v", w.Code, ck)
	}
	me := decode[api.Me](t, e.do(http.MethodGet, "/v1/auth/me", "", nil))
	if me.ID != api.DevUserID || me.Locale != "fr" || len(me.Permissions) != 1 || !me.CanAdminMode {
		t.Fatalf("me: %+v", me)
	}
	p, err := e.verifier.Verify(e.authz.LastToken)
	if err != nil || p.Kind != principal.KindUser || p.ACR != "passkey" || p.AuthTime.IsZero() || p.IP != "192.0.2.10" {
		t.Fatalf("token sent to authz: %v %+v", err, p)
	}
	if w := e.do(http.MethodPost, "/v1/auth/logout", "", nil); w.Code != http.StatusNoContent || e.cookie != "" {
		t.Fatalf("logout: %d", w.Code)
	}
	if w := e.do(http.MethodGet, "/v1/auth/me", "", nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("me after logout: %d", w.Code)
	}
	if w := e.do(http.MethodPost, "/v1/auth/logout", "", nil); w.Code != http.StatusNoContent {
		t.Fatalf("logout without session: %d", w.Code)
	}
	evs := e.waitMessages("gateway.session.v1", 3)
	types := []string{evs[0]["type"].(string), evs[1]["type"].(string), evs[2]["type"].(string)}
	if strings.Join(types, ",") != "gateway.session.failed,gateway.session.created,gateway.session.ended" {
		t.Fatalf("events: %v", types)
	}
	data := evs[1]["data"].(map[string]any)
	if data["user_id"] != api.DevUserID || data["method"] != "dev" || data["ip"] != "192.0.2.10" {
		t.Fatalf("event data: %v", data)
	}
	e.waitMessages("audit.records.v1", 3)
}

func TestDevLoginGuards(t *testing.T) {
	e := newEnv(t, nil)
	for i := range 4 {
		w := e.do(http.MethodPost, "/v1/auth/dev-login", `{"username":"x","password":"y"}`, nil)
		if want := map[bool]int{true: 401, false: 429}[i < 3]; w.Code != want {
			t.Fatalf("attempt %d: %d", i, w.Code)
		}
		if i == 3 && w.Header().Get("Retry-After") == "" {
			t.Fatal("missing Retry-After")
		}
	}
	if w := e.do(http.MethodPost, "/v1/auth/dev-login", `{}`, nil); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("validation: %d", w.Code)
	}
	if w := e.do(http.MethodPost, "/v1/auth/dev-login", `{"username":"admin","password":"admin"}`, map[string]string{"Origin": "https://evil.example"}); w.Code != http.StatusForbidden {
		t.Fatalf("login CSRF: %d", w.Code)
	}

	off := newEnv(t, func(c *config.Config) { c.DevLogin = false; c.OIDC.IssuerURL = "" })
	if c := decode[api.AuthConfig](t, off.do(http.MethodGet, "/v1/auth/config", "", nil)); c.DevLogin || c.OIDC {
		t.Fatalf("config: %+v", c)
	}
	if w := off.do(http.MethodPost, "/v1/auth/dev-login", `{"username":"admin","password":"admin"}`, nil); w.Code != http.StatusNotFound {
		t.Fatalf("disabled dev login: %d", w.Code)
	}
	for _, p := range []string{"/v1/auth/login", "/v1/auth/callback", "/v1/auth/step-up"} {
		if w := off.do(http.MethodGet, p, "", nil); w.Code != http.StatusNotFound {
			t.Fatalf("%s without oidc: %d", p, w.Code)
		}
	}
	dev := newEnv(t, func(c *config.Config) { c.OIDC.IssuerURL = "" })
	w := dev.do(http.MethodGet, "/v1/auth/login?redirect=/app/events", "", nil)
	if want := webOrigin + "/login?redirect=%2Fapp%2Fevents"; w.Code != http.StatusFound || w.Header().Get("Location") != want {
		t.Fatalf("login with dev login only: %d %s", w.Code, w.Header().Get("Location"))
	}
	prod := newEnv(t, func(c *config.Config) { c.Env = "production" })
	if w := prod.do(http.MethodPost, "/v1/auth/dev-login", `{"username":"admin","password":"admin"}`, nil); w.Code != http.StatusNotFound {
		t.Fatalf("dev login in production: %d", w.Code)
	}
	if prod.do(http.MethodGet, "/v1/auth/config", "", nil).Header().Get("Strict-Transport-Security") == "" {
		t.Fatal("hsts in production")
	}
}

func TestProxyIdentity(t *testing.T) {
	e := newEnv(t, nil)
	if w := e.do(http.MethodGet, "/v1/members/x", "", nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous protected route: %d", w.Code)
	}
	e.devLogin()
	forged := map[string]string{principal.Header: "forged", "X-Atl-Owner": "x", api.AdminModeHeader: "1"}
	if w := e.do(http.MethodGet, "/v1/members/x?q=1", "", forged); w.Code != http.StatusOK {
		t.Fatalf("proxied: %d %s", w.Code, w.Body)
	}
	p := e.upstreamPrincipal()
	if p.Kind != principal.KindUser || p.ID != api.DevUserID || !p.AdminMode || p.RequestID == "" {
		t.Fatalf("principal: %+v", p)
	}
	r := e.up.lastRequest()
	if r.Header.Get("X-Atl-Owner") != "" || r.Header.Get(api.AdminModeHeader) != "" || r.Header.Get("Cookie") != "" || r.URL.RawQuery != "q=1" {
		t.Fatalf("headers leaked upstream: %v", r.Header)
	}
	e.do(http.MethodGet, "/v1/members/x", "", nil)
	if e.upstreamPrincipal().AdminMode {
		t.Fatal("admin mode without header")
	}
	if w := e.do(http.MethodPost, "/v1/members/x", "{}", map[string]string{"Origin": ""}); w.Code != http.StatusForbidden {
		t.Fatalf("csrf: %d", w.Code)
	}
	for path, want := range map[string]int{"/v1/audit/records": 503, "/healthz": 200, "/other": 404, "/v1/auth/nope": 404, "/v1/members/../audit": 400,
		"/internal/v1/attachments/authorize": 404, "/v1/members/../../internal/v1/attachments/authorize": 400} {
		if w := e.do(http.MethodGet, path, "", nil); w.Code != want {
			t.Fatalf("%s: %d", path, w.Code)
		}
	}
	// Unknown session cookie: anonymous and cleared.
	e.cookie = "unknown"
	if w := e.do(http.MethodGet, "/v1/members/x", "", nil); w.Code != http.StatusUnauthorized || e.cookie != "" {
		t.Fatalf("unknown cookie: %d", w.Code)
	}
}

func TestPublicCached(t *testing.T) {
	e := newEnv(t, nil)
	for range 3 {
		if w := e.do(http.MethodGet, "/v1/public/settings", "", map[string]string{api.AdminModeHeader: "1"}); w.Code != http.StatusOK {
			t.Fatalf("public: %d", w.Code)
		}
	}
	if e.up.calls.Load() != 1 {
		t.Fatalf("upstream calls: %d", e.up.calls.Load())
	}
	if p := e.upstreamPrincipal(); p.Kind != principal.KindAnonymous || p.AdminMode || p.IP != "192.0.2.10" {
		t.Fatalf("anonymous principal: %+v", p)
	}
}

func TestDeviceKeys(t *testing.T) {
	e := newEnv(t, nil)
	const key = "atl_dv12_s3cr3ts3cr3ts3cr3t"
	e.authz.SetKey(key, &authzv1.AuthenticateAPIKeyResponse{KeyId: "01KEY", OwnerKind: "device", OwnerId: "01DEV"})
	bearer := map[string]string{"Authorization": "Bearer " + key, "Origin": ""}
	if w := e.do(http.MethodGet, "/v1/members/x", "", bearer); w.Code != http.StatusForbidden {
		t.Fatalf("device key outside the agent API: %d", w.Code)
	}
	if w := e.do(http.MethodPost, "/v1/devices/agent/heartbeat", "{}", bearer); w.Code != http.StatusOK {
		t.Fatalf("agent API: %d %s", w.Code, w.Body)
	}
	if p := e.upstreamPrincipal(); p.OwnerKind != principal.OwnerDevice || p.OwnerID != "01DEV" {
		t.Fatalf("principal: %+v", p)
	}
}

func TestAPIKeys(t *testing.T) {
	e := newEnv(t, nil)
	const key = "atl_ab12_s3cr3ts3cr3ts3cr3t"
	e.authz.SetKey(key, &authzv1.AuthenticateAPIKeyResponse{KeyId: "01KEY", OwnerKind: "project", OwnerId: "01PROJ"})
	bearer := map[string]string{"Authorization": "Bearer " + key}
	if w := e.do(http.MethodPost, "/v1/members/x", "{}", map[string]string{"Authorization": "Bearer " + key, "Origin": ""}); w.Code != http.StatusOK {
		t.Fatalf("api key: %d %s", w.Code, w.Body)
	}
	p := e.upstreamPrincipal()
	if p.Kind != principal.KindAPIKey || p.ID != "01KEY" || p.OwnerKind != principal.OwnerProject || p.OwnerID != "01PROJ" {
		t.Fatalf("principal: %+v", p)
	}
	if e.up.lastRequest().Header.Get("Authorization") != "" {
		t.Fatal("api key forwarded upstream")
	}
	recs := e.waitMessages("audit.records.v1", 1)
	if recs[0]["action"] != "gateway.apikey.request" || recs[0]["actor_kind"] != "api_key" || recs[0]["outcome"] != "success" ||
		recs[0]["refs"].(map[string]any)["key_id"] != "01KEY" {
		t.Fatalf("audit: %v", recs[0])
	}
	if w := e.do(http.MethodGet, "/v1/auth/me", "", bearer); w.Code != http.StatusUnauthorized {
		t.Fatalf("me with api key: %d", w.Code)
	}
	for _, h := range []string{"Bearer atl_ab12_wrongwrongwrong", "Basic YTpi"} {
		if w := e.do(http.MethodGet, "/v1/members/x", "", map[string]string{"Authorization": h}); w.Code != http.StatusUnauthorized {
			t.Fatalf("%s: %d", h, w.Code)
		}
	}
	recs = e.waitMessages("audit.records.v1", 3)
	if recs[len(recs)-1]["action"] != "gateway.apikey.authenticate" || recs[len(recs)-1]["outcome"] != "denied" {
		t.Fatalf("denied audit: %v", recs[len(recs)-1])
	}
	for range 2 {
		e.do(http.MethodGet, "/v1/members/x", "", map[string]string{"Authorization": "Bearer atl_ab12_wrongwrongwrong"})
	}
	if w := e.do(http.MethodGet, "/v1/members/x", "", map[string]string{"Authorization": "Bearer atl_ab12_wrongwrongwrong"}); w.Code != http.StatusTooManyRequests {
		t.Fatalf("auth failures not limited: %d", w.Code)
	}
	e.authz.Fail.Store(true)
	if w := e.do(http.MethodGet, "/v1/members/x", "", map[string]string{"Authorization": "Bearer atl_ab12_otherotherother"}); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("authz down: %d", w.Code)
	}
}

func TestDegraded(t *testing.T) {
	e := newEnv(t, nil)
	e.devLogin()
	e.authz.Fail.Store(true)
	if w := e.do(http.MethodGet, "/v1/auth/me", "", nil); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("me with authz down: %d", w.Code)
	}
	e.valkey.Close()
	w := e.do(http.MethodGet, "/v1/members/x", "", nil)
	if p := decode[problem.Problem](t, w); w.Code != http.StatusServiceUnavailable || p.Code != "session_unavailable" {
		t.Fatalf("valkey down with session: %d %+v", w.Code, p)
	}
	e.cookie = ""
	if w := e.do(http.MethodGet, "/v1/public/settings", "", nil); w.Code != http.StatusOK {
		t.Fatalf("public with valkey down: %d", w.Code)
	}
	if w := e.do(http.MethodPost, "/v1/auth/dev-login", `{"username":"admin","password":"admin"}`, nil); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("dev login with valkey down: %d", w.Code)
	}
	if w := e.do(http.MethodGet, "/v1/auth/login", "", nil); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("login with valkey down: %d", w.Code)
	}
}

func TestSafeRedirect(t *testing.T) {
	for in, want := range map[string]string{
		"/app": "/app", "/app/projects?x=1": "/app/projects?x=1", "/app?a": "/app?a", "/app#x": "/app#x",
		"": "/app", "https://evil.example/app": "/app", "//evil.example": "/app", "/application": "/app",
		"/app//evil.example": "/app", "/app/\\evil": "/app", "/app/\r\nx": "/app", "/public": "/app",
	} {
		if got := api.SafeRedirect(in); got != want {
			t.Fatalf("%q: %q", in, got)
		}
	}
}
