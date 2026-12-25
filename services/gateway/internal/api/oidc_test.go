package api_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/api"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/config"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/session"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/testutil"
)

var noFollow = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// authorize follows the redirect of a login to the provider and returns the callback URI.
func (e *env) authorize(login *testutil.Recorder) string {
	e.t.Helper()
	res, err := noFollow.Get(login.Header().Get("Location"))
	if err != nil {
		e.t.Fatal(err)
	}
	_ = res.Body.Close()
	cb, _ := url.Parse(res.Header.Get("Location"))
	return cb.RequestURI()
}

// oidcLogin runs the browser side of the flow started at path and returns the final redirect.
func (e *env) oidcLogin(path string) string {
	e.t.Helper()
	w := e.do(http.MethodGet, path, "", nil)
	if w.Code != http.StatusFound || !strings.HasPrefix(w.Header().Get("Location"), e.idp.URL+"/auth?") {
		e.t.Fatalf("start: %d %s", w.Code, w.Header().Get("Location"))
	}
	w = e.do(http.MethodGet, e.authorize(w), "", nil)
	if w.Code != http.StatusFound {
		e.t.Fatalf("callback: %d %s", w.Code, w.Body)
	}
	return w.Header().Get("Location")
}

func TestOIDCLogin(t *testing.T) {
	e := newEnv(t, nil)
	e.idp.ACR = "passkey"
	if loc := e.oidcLogin("/v1/auth/login?redirect=https://evil.example"); loc != webOrigin+"/app" {
		t.Fatalf("open redirect: %s", loc)
	}
	first := e.cookie
	me := decode[api.Me](t, e.do(http.MethodGet, "/v1/auth/me", "", nil))
	if me.ID != e.idp.Subject || me.DisplayName != "Ada" || me.Email != e.idp.Email || me.Locale != "en" || me.Permissions == nil {
		t.Fatalf("me: %+v", me)
	}
	// A new login rotates the session.
	if loc := e.oidcLogin("/v1/auth/login?redirect=/app/projects"); loc != webOrigin+"/app/projects" {
		t.Fatalf("redirect: %s", loc)
	}
	second := e.cookie
	e.cookie = first
	if w := e.do(http.MethodGet, "/v1/auth/me", "", nil); w.Code != http.StatusUnauthorized {
		t.Fatal("old session survived login")
	}
	e.cookie = second

	// An OIDC login is not a step-up, even when the provider names its level like the one of the gateway.
	e.do(http.MethodGet, "/v1/members", "", nil)
	if p := e.upstreamPrincipal(); p.ACR != "" || !p.AuthTime.IsZero() || p.SteppedUp("passkey", 15*time.Minute, time.Now()) {
		t.Fatalf("login stepped up: %+v", p)
	}
	if w := e.do(http.MethodGet, "/v1/auth/step-up", "", nil); w.Code != http.StatusNotFound {
		t.Fatalf("OIDC step-up redirect still served: %d", w.Code)
	}

	w := e.do(http.MethodPost, "/v1/auth/logout", "", nil)
	out := decode[api.LogoutResult](t, w)
	if w.Code != http.StatusOK || !strings.HasPrefix(out.EndSessionURL, e.idp.URL+"/logout?") || len(e.idp.Revoked) != 1 {
		t.Fatalf("logout: %d %+v", w.Code, out)
	}
	evs := e.waitMessages("gateway.session.v1", 3)
	if evs[0]["data"].(map[string]any)["method"] != "oidc" || evs[2]["type"] != "gateway.session.ended" {
		t.Fatalf("events: %v", evs)
	}
}

// TestOIDCFlowIsBoundToBrowser: a callback URL obtained by an attacker must not sign a victim in.
func TestOIDCFlowIsBoundToBrowser(t *testing.T) {
	e := newEnv(t, func(c *config.Config) { c.CookieSecure = true })
	callback := func() string {
		t.Helper()
		w := e.do(http.MethodGet, "/v1/auth/login?redirect=/app/x", "", nil)
		ck := w.Result().Cookies()
		if len(ck) != 1 || ck[0].Name != api.LoginCookie || !ck[0].HttpOnly || !ck[0].Secure ||
			ck[0].SameSite != http.SameSiteLaxMode || ck[0].Path != "/v1/auth" || ck[0].MaxAge != 600 || len(ck[0].Value) != 43 {
			t.Fatalf("login cookie: %+v", ck)
		}
		return e.authorize(w)
	}
	for name, victim := range map[string]string{"no cookie": "", "other cookie": session.NewID()} {
		e.login = ""
		cb := callback()
		own := e.login
		e.login = victim
		if w := e.do(http.MethodGet, cb, "", nil); w.Header().Get("Location") != webOrigin+"/login?error=login_failed" || e.cookie != "" {
			t.Fatalf("%s: signed in: %s", name, w.Header().Get("Location"))
		}
		e.login = own
		if e.do(http.MethodGet, cb, "", nil); e.cookie != "" {
			t.Fatalf("%s: flow used twice", name)
		}
	}
	// Logins started in two tabs both complete.
	first, second := callback(), callback()
	for _, cb := range []string{first, second} {
		if w := e.do(http.MethodGet, cb, "", nil); w.Header().Get("Location") != webOrigin+"/app/x" || e.cookie == "" {
			t.Fatalf("own browser: %s", w.Header().Get("Location"))
		}
	}
}

func TestOIDCFailures(t *testing.T) {
	e := newEnv(t, nil)
	failed := webOrigin + "/login?error=login_failed"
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
	if e.cookie != "" {
		t.Fatal("session created on failure")
	}
	e.waitMessages("gateway.session.v1", 3)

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

// TestLogoutDuringRefresh: a session ended while its tokens are refreshed stays ended.
func TestLogoutDuringRefresh(t *testing.T) {
	e := newEnv(t, nil)
	e.idp.ExpiresIn = 10
	e.oidcLogin("/v1/auth/login")
	id := e.cookie
	e.idp.OnRefresh = func() {
		if err := e.gw.Sessions.Delete(context.Background(), id); err != nil {
			t.Error(err)
		}
	}
	if w := e.do(http.MethodGet, "/v1/members", "", nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("request after logout: %d", w.Code)
	}
	if _, err := e.gw.Sessions.Get(context.Background(), id); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("session recreated: %v", err)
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
