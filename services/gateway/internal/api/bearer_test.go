package api_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/api"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/config"
)

const mcpAudience = "https://mcp.example.org/mcp"

func withAudience(c *config.Config) { c.OAuthAudiences = []string{mcpAudience} }

func bearer(tok string) map[string]string { return map[string]string{"Authorization": "Bearer " + tok} }

func TestOAuthAccessTokenWithoutStepUp(t *testing.T) {
	e := newEnv(t, withAudience)
	w := e.do(http.MethodPost, "/v1/members/x", `{}`, map[string]string{
		"Authorization": "Bearer " + e.idp.AccessToken(mcpAudience, time.Hour), "Origin": "",
	})
	if w.Code != http.StatusOK {
		t.Fatalf("access token: %d %s", w.Code, w.Body)
	}
	p := e.upstreamPrincipal()
	if p.Kind != principal.KindUser || p.ID != e.idp.Subject || p.ACR != "" || !p.AuthTime.IsZero() || !p.Bearer {
		t.Fatalf("principal = %+v", p)
	}
}

func TestOAuthAccessTokenRejected(t *testing.T) {
	e := newEnv(t, withAudience)
	for name, tok := range map[string]string{
		"other audience": e.idp.AccessToken("https://other.example/mcp", time.Hour),
		"expired":        e.idp.AccessToken(mcpAudience, -time.Minute),
	} {
		w := e.do(http.MethodGet, "/v1/members/x", "", bearer(tok))
		if p := decode[problem.Problem](t, w); w.Code != http.StatusUnauthorized || p.Detail != "invalid access token" {
			t.Fatalf("%s: %d %+v", name, w.Code, p)
		}
	}
	rec := e.waitMessages("audit.records.v1", 1)[0]
	if rec["action"] != "gateway.oauth.authenticate" || rec["outcome"] != "denied" {
		t.Fatalf("audit = %v", rec)
	}
}

func TestOAuthIdentityProviderDown(t *testing.T) {
	down := httptest.NewServer(http.NotFoundHandler())
	down.Close()
	e := newEnv(t, func(c *config.Config) { withAudience(c); c.OIDC.IssuerURL = down.URL })
	tok := e.idp.AccessToken(mcpAudience, time.Hour)
	if w := e.do(http.MethodGet, "/v1/members/x", "", bearer(tok)); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("idp down: %d %s", w.Code, w.Body)
	}
}

func TestJWTWithoutAudiencesIsNotAccepted(t *testing.T) {
	e := newEnv(t, func(c *config.Config) { c.DevLogin = false })
	w := e.do(http.MethodGet, "/v1/members/x", "", bearer(e.idp.AccessToken(mcpAudience, time.Hour)))
	if p := decode[problem.Problem](t, w); w.Code != http.StatusUnauthorized || p.Detail != "invalid API key" {
		t.Fatalf("%d %+v", w.Code, p)
	}
}

func TestDevSessionBearer(t *testing.T) {
	e := newEnv(t, nil)
	e.devLogin()
	sid := e.cookie
	e.cookie = ""
	if w := e.do(http.MethodGet, "/v1/members/x", "", bearer(sid)); w.Code != http.StatusOK {
		t.Fatalf("dev bearer: %d %s", w.Code, w.Body)
	}
	if p := e.upstreamPrincipal(); p.ID != api.DevUserID || p.ACR != "" || !p.Bearer {
		t.Fatalf("principal = %+v", p)
	}
	w := e.do(http.MethodGet, "/v1/members/x", "", bearer("unknown-session-id-unknown-session-id"))
	if p := decode[problem.Problem](t, w); w.Code != http.StatusUnauthorized || p.Detail != "invalid bearer token" {
		t.Fatalf("unknown session: %d %+v", w.Code, p)
	}
	e.valkey.Close()
	if w := e.do(http.MethodGet, "/v1/members/x", "", bearer(sid)); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("store down: %d %s", w.Code, w.Body)
	}
}

func TestUnsupportedAuthorizationScheme(t *testing.T) {
	e := newEnv(t, nil)
	w := e.do(http.MethodGet, "/v1/members/x", "", map[string]string{"Authorization": "Basic Zm9vOmJhcg=="})
	if p := decode[problem.Problem](t, w); w.Code != http.StatusUnauthorized || p.Detail != "unsupported authorization scheme" {
		t.Fatalf("%d %+v", w.Code, p)
	}
}
