package oidcauth_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"golang.org/x/oauth2"

	"github.com/Atelier-Epita/intranet/services/gateway/internal/config"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/oidcauth"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/testutil/fakeoidc"
)

func setup(t *testing.T) (*oidcauth.Provider, *fakeoidc.Provider) {
	f := fakeoidc.New()
	t.Cleanup(f.Close)
	p := oidcauth.New(config.OIDC{
		IssuerURL: f.URL, ClientID: "intranet", ClientSecret: "secret", RedirectURL: "http://gw/v1/auth/callback",
		PostLogoutRedirectURL: "http://web/", Scopes: []string{"openid"}, StepUpACR: "passkey",
	}, nil)
	return p, f
}

// authorize follows the fake authorization endpoint and returns the code.
func authorize(t *testing.T, authURL string) string {
	c := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := c.Get(authURL)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	loc, _ := url.Parse(res.Header.Get("Location"))
	return loc.Query().Get("code")
}

func TestFlow(t *testing.T) {
	ctx := context.Background()
	p, f := setup(t)
	verifier := oauth2.GenerateVerifier()
	u, err := p.AuthURL(ctx, "st", "no", verifier, true)
	if err != nil || !strings.Contains(u, "acr_values=passkey") || !strings.Contains(u, "code_challenge=") {
		t.Fatalf("auth url: %v %s", err, u)
	}
	id, err := p.Exchange(ctx, authorize(t, u), verifier, "no")
	if err != nil {
		t.Fatal(err)
	}
	if id.Subject != f.Subject || id.Email != f.Email || id.ACR != "passkey" || id.AuthTime.IsZero() || id.Tokens.Refresh == "" {
		t.Fatalf("identity: %+v", id)
	}
	tok, err := p.Refresh(ctx, id.Tokens)
	if err != nil || tok.Access == "" || tok.ID == "" {
		t.Fatalf("refresh: %v", err)
	}
	f.FailRefresh = true
	if _, err := p.Refresh(ctx, id.Tokens); !oidcauth.IsInvalidGrant(err) {
		t.Fatalf("invalid grant: %v", err)
	}
	if oidcauth.IsInvalidGrant(errors.New("x")) {
		t.Fatal("plain error")
	}
	if err := p.Revoke(ctx, "rt"); err != nil || len(f.Revoked) != 1 {
		t.Fatalf("revoke: %v", err)
	}
	end := p.EndSessionURL(ctx, "idt")
	if !strings.HasPrefix(end, f.URL+"/logout?") || !strings.Contains(end, "id_token_hint=idt") {
		t.Fatalf("end session: %s", end)
	}
}

func TestRejections(t *testing.T) {
	ctx := context.Background()
	p, _ := setup(t)
	verifier := oauth2.GenerateVerifier()
	u, _ := p.AuthURL(ctx, "st", "nonce", verifier, false)
	if strings.Contains(u, "acr_values") {
		t.Fatal("acr without step-up")
	}
	if _, err := p.Exchange(ctx, authorize(t, u), oauth2.GenerateVerifier(), "nonce"); err == nil {
		t.Fatal("wrong PKCE verifier accepted")
	}
	u, _ = p.AuthURL(ctx, "st", "nonce", verifier, false)
	if _, err := p.Exchange(ctx, authorize(t, u), verifier, "other"); err == nil {
		t.Fatal("nonce mismatch accepted")
	}
}

func TestUsernameFallbackAndRevokeFailure(t *testing.T) {
	ctx := context.Background()
	p, f := setup(t)
	f.Name = ""
	verifier := oauth2.GenerateVerifier()
	u, _ := p.AuthURL(ctx, "st", "n", verifier, false)
	id, err := p.Exchange(ctx, authorize(t, u), verifier, "n")
	if err != nil || id.Name != "ada" {
		t.Fatalf("name must fall back to preferred_username: %v %+v", err, id)
	}
	f.Close()
	if err := p.Revoke(ctx, "rt"); err == nil {
		t.Fatal("revoke with provider down")
	}
}

func TestDiscoveryFailure(t *testing.T) {
	ctx := context.Background()
	p := oidcauth.New(config.OIDC{IssuerURL: "http://127.0.0.1:1"}, nil)
	if _, err := p.AuthURL(ctx, "s", "n", "v", false); err == nil {
		t.Fatal("expected discovery error")
	}
	if _, err := p.Exchange(ctx, "c", "v", "n"); err == nil {
		t.Fatal("exchange")
	}
	if _, err := p.Refresh(ctx, oidcauth.Tokens{}); err == nil {
		t.Fatal("refresh")
	}
	if err := p.Revoke(ctx, "x"); err == nil {
		t.Fatal("revoke")
	}
	if p.EndSessionURL(ctx, "") != "" {
		t.Fatal("end session")
	}
}
