package api_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/api"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/config"
)

var noFollow = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// oidcLogin runs the browser side of the flow started at path and returns the final redirect.
func (e *env) oidcLogin(path string) string {
	e.t.Helper()
	w := e.do(http.MethodGet, path, "", nil)
	if w.Code != http.StatusFound || !strings.HasPrefix(w.Header().Get("Location"), e.idp.URL+"/auth?") {
		e.t.Fatalf("start: %d %s", w.Code, w.Header().Get("Location"))
	}
	res, err := noFollow.Get(w.Header().Get("Location"))
	if err != nil {
		e.t.Fatal(err)
	}
	_ = res.Body.Close()
	cb, _ := url.Parse(res.Header.Get("Location"))
	w = e.do(http.MethodGet, cb.RequestURI(), "", nil)
	if w.Code != http.StatusFound {
		e.t.Fatalf("callback: %d %s", w.Code, w.Body)
	}
	return w.Header().Get("Location")
}

func TestOIDCLogin(t *testing.T) {
	e := newEnv(t, nil)
	if loc := e.oidcLogin("/v1/auth/login?redirect=https://evil.example"); loc != webOrigin+"/app" {
		t.Fatalf("open redirect: %s", loc)
	}
	first := e.cookie
	me := decode[api.Me](t, e.do(http.MethodGet, "/v1/auth/me", "", nil))
	if me.ID != e.idp.Subject || me.DisplayName != "Ada" || me.Email != e.idp.Email || me.Locale != "en" || me.Permissions == nil {
		t.Fatalf("me: %+v", me)
	}
	// A new login rotates the session.
	if loc := e.oidcLogin("/v1/auth/login?redirect=/app/projets"); loc != webOrigin+"/app/projets" {
		t.Fatalf("redirect: %s", loc)
	}
	second := e.cookie
	e.cookie = first
	if w := e.do(http.MethodGet, "/v1/auth/me", "", nil); w.Code != http.StatusUnauthorized {
		t.Fatal("old session survived login")
	}
	e.cookie = second

	// Step-up re-authenticates with acr_values and refreshes ACR / auth_time.
	if loc := e.oidcLogin("/v1/auth/step-up?redirect=/app/finances"); loc != webOrigin+"/app/finances" {
		t.Fatalf("step-up redirect: %s", loc)
	}
	e.do(http.MethodGet, "/v1/members", "", nil)
	if p := e.upstreamPrincipal(); p.ACR != "passkey" || !p.SteppedUp("passkey", 15*time.Minute, time.Now()) {
		t.Fatalf("step-up principal: %+v", p)
	}

	w := e.do(http.MethodPost, "/v1/auth/logout", "", nil)
	out := decode[api.LogoutResult](t, w)
	if w.Code != http.StatusOK || !strings.HasPrefix(out.EndSessionURL, e.idp.URL+"/logout?") || len(e.idp.Revoked) != 1 {
		t.Fatalf("logout: %d %+v", w.Code, out)
	}
	evs := e.waitMessages("gateway.session.v1", 4)
	if evs[0]["data"].(map[string]any)["method"] != "oidc" || evs[3]["type"] != "gateway.session.ended" {
		t.Fatalf("events: %v", evs)
	}
}

func TestOIDCFailures(t *testing.T) {
	e := newEnv(t, nil)
	failed := webOrigin + "/connexion?error=login_failed"
	if w := e.do(http.MethodGet, "/v1/auth/callback?state=forged&code=x", "", nil); w.Header().Get("Location") != failed {
		t.Fatalf("forged state: %d %s", w.Code, w.Header().Get("Location"))
	}
	start := func(path string) string {
		w := e.do(http.MethodGet, path, "", nil)
		u, _ := url.Parse(w.Header().Get("Location"))
		return u.Query().Get("state")
	}
	state := start("/v1/auth/login")
	if w := e.do(http.MethodGet, "/v1/auth/callback?error=access_denied&state="+state, "", nil); w.Header().Get("Location") != failed {
		t.Fatal("provider error")
	}
	state = start("/v1/auth/login")
	if w := e.do(http.MethodGet, "/v1/auth/callback?code=bad&state="+state, "", nil); w.Header().Get("Location") != failed {
		t.Fatal("bad code")
	}
	e.idp.StepUpACR = "1"
	if loc := e.oidcLogin("/v1/auth/step-up"); loc != failed {
		t.Fatalf("weak step-up accepted: %s", loc)
	}
	if e.cookie != "" {
		t.Fatal("session created on failure")
	}
	e.waitMessages("gateway.session.v1", 4)

	down := newEnv(t, func(c *config.Config) { c.OIDC.IssuerURL = "http://127.0.0.1:1" })
	if w := down.do(http.MethodGet, "/v1/auth/login", "", nil); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("idp down: %d", w.Code)
	}
	down.valkey.Close()
	if w := down.do(http.MethodGet, "/v1/auth/callback?state=x", "", nil); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("callback with valkey down: %d", w.Code)
	}
}

func TestTokenRefresh(t *testing.T) {
	e := newEnv(t, nil)
	e.idp.ExpiresIn = 10
	e.oidcLogin("/v1/auth/login")
	if w := e.do(http.MethodGet, "/v1/members", "", nil); w.Code != http.StatusOK {
		t.Fatalf("refresh ok: %d", w.Code)
	}
	e.valkey.FastForward(11 * time.Second)
	e.idp.FailRefresh = true
	if w := e.do(http.MethodGet, "/v1/members", "", nil); w.Code != http.StatusUnauthorized || e.cookie != "" {
		t.Fatalf("revoked refresh token must end the session: %d", w.Code)
	}
	evs := e.waitMessages("gateway.session.v1", 2)
	if evs[1]["type"] != "gateway.session.ended" || evs[1]["data"].(map[string]any)["reason"] != "refresh_failed" {
		t.Fatalf("ended event: %v", evs[1])
	}
}

func TestDevStepUp(t *testing.T) {
	e := newEnv(t, func(c *config.Config) { c.OIDC.IssuerURL = "" })
	if w := e.do(http.MethodGet, "/v1/auth/step-up", "", nil); w.Code != http.StatusNotFound {
		t.Fatalf("step-up without session: %d", w.Code)
	}
	e.devLogin()
	before := e.cookie
	w := e.do(http.MethodGet, "/v1/auth/step-up?redirect=/app/x", "", nil)
	if w.Code != http.StatusFound || w.Header().Get("Location") != webOrigin+"/app/x" || e.cookie == before || e.cookie == "" {
		t.Fatalf("dev step-up: %d %s", w.Code, w.Header().Get("Location"))
	}
	e.do(http.MethodGet, "/v1/members", "", nil)
	if p := e.upstreamPrincipal(); p.Kind != principal.KindUser || p.ACR != "passkey" {
		t.Fatalf("principal: %+v", p)
	}
	e.valkey.Close()
	e.cookie = ""
	if w := e.do(http.MethodGet, "/v1/auth/step-up", "", nil); w.Code != http.StatusNotFound {
		t.Fatalf("step-up anonymous: %d", w.Code)
	}
}
