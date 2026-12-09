// Package oidcauth implements the OIDC Authorization Code + PKCE client (Keycloak).
//
// Discovery is lazy so the gateway starts even when the identity provider is down.
package oidcauth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/Atelier-Epita/intranet/services/gateway/internal/config"
)

// Tokens are the OAuth tokens kept server side.
type Tokens struct {
	Access  string
	Refresh string
	ID      string
	Expiry  time.Time
}

// Identity is the verified result of a login.
type Identity struct {
	Subject  string
	Name     string
	Email    string
	Picture  string
	Locale   string
	ACR      string
	AuthTime time.Time
	Tokens   Tokens
}

// ErrInvalidAccessToken is returned when a bearer access token is not acceptable.
var ErrInvalidAccessToken = errors.New("oidcauth: invalid access token")

// Access is a verified bearer access token.
type Access struct {
	Subject string
	Expiry  time.Time
}

type discovered struct {
	oauth      oauth2.Config
	verifier   *oidc.IDTokenVerifier
	access     *oidc.IDTokenVerifier
	endSession string
	revocation string
}

// Provider is a lazily discovered OIDC relying party.
type Provider struct {
	cfg config.OIDC
	hc  *http.Client
	mu  sync.Mutex
	d   *discovered
}

// New returns a provider; hc is used for every call to the identity provider.
func New(cfg config.OIDC, hc *http.Client) *Provider {
	if hc == nil {
		hc = &http.Client{Timeout: 10 * time.Second}
	}
	return &Provider{cfg: cfg, hc: hc}
}

func (p *Provider) ctx(ctx context.Context) context.Context { return oidc.ClientContext(ctx, p.hc) }

func (p *Provider) discover(ctx context.Context) (*discovered, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.d != nil {
		return p.d, nil
	}
	// The provider keeps the context for later JWKS fetches: drop cancellation.
	prov, err := oidc.NewProvider(p.ctx(context.WithoutCancel(ctx)), p.cfg.IssuerURL)
	if err != nil {
		return nil, fmt.Errorf("oidcauth: discovery: %w", err)
	}
	var extra struct {
		EndSession string `json:"end_session_endpoint"`
		Revocation string `json:"revocation_endpoint"`
	}
	_ = prov.Claims(&extra)
	p.d = &discovered{
		oauth: oauth2.Config{
			ClientID: p.cfg.ClientID, ClientSecret: p.cfg.ClientSecret, Endpoint: prov.Endpoint(),
			RedirectURL: p.cfg.RedirectURL, Scopes: p.cfg.Scopes,
		},
		verifier:   prov.Verifier(&oidc.Config{ClientID: p.cfg.ClientID}),
		access:     prov.Verifier(&oidc.Config{SkipClientIDCheck: true}),
		endSession: extra.EndSession,
		revocation: extra.Revocation,
	}
	return p.d, nil
}

// AuthURL returns the authorization URL.
func (p *Provider) AuthURL(ctx context.Context, state, nonce, verifier string) (string, error) {
	d, err := p.discover(ctx)
	if err != nil {
		return "", err
	}
	return d.oauth.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier), oidc.Nonce(nonce)), nil
}

type idClaims struct {
	Name              string `json:"name"`
	PreferredUsername string `json:"preferred_username"`
	Email             string `json:"email"`
	Picture           string `json:"picture"`
	Locale            string `json:"locale"`
	ACR               string `json:"acr"`
	AuthTime          int64  `json:"auth_time"`
}

// Exchange redeems the code with the PKCE verifier and verifies the ID token and nonce.
func (p *Provider) Exchange(ctx context.Context, code, verifier, nonce string) (Identity, error) {
	d, err := p.discover(ctx)
	if err != nil {
		return Identity{}, err
	}
	tok, err := d.oauth.Exchange(p.ctx(ctx), code, oauth2.VerifierOption(verifier))
	if err != nil {
		return Identity{}, fmt.Errorf("oidcauth: exchange: %w", err)
	}
	rawID, _ := tok.Extra("id_token").(string)
	idt, err := d.verifier.Verify(p.ctx(ctx), rawID)
	if err != nil {
		return Identity{}, fmt.Errorf("oidcauth: verify id token: %w", err)
	}
	if idt.Nonce == "" || idt.Nonce != nonce {
		return Identity{}, errors.New("oidcauth: nonce mismatch")
	}
	var c idClaims
	if err := idt.Claims(&c); err != nil {
		return Identity{}, fmt.Errorf("oidcauth: claims: %w", err)
	}
	id := Identity{
		Subject: idt.Subject, Name: c.Name, Email: c.Email, Picture: c.Picture, Locale: c.Locale, ACR: c.ACR,
		Tokens: Tokens{Access: tok.AccessToken, Refresh: tok.RefreshToken, ID: rawID, Expiry: tok.Expiry},
	}
	if id.Name == "" {
		id.Name = c.PreferredUsername
	}
	if c.AuthTime > 0 {
		id.AuthTime = time.Unix(c.AuthTime, 0).UTC()
	}
	return id, nil
}

// Refresh renews the tokens with a refresh token.
func (p *Provider) Refresh(ctx context.Context, t Tokens) (Tokens, error) {
	d, err := p.discover(ctx)
	if err != nil {
		return t, err
	}
	src := d.oauth.TokenSource(p.ctx(ctx), &oauth2.Token{RefreshToken: t.Refresh, Expiry: time.Unix(1, 0)})
	tok, err := src.Token()
	if err != nil {
		return t, fmt.Errorf("oidcauth: refresh: %w", err)
	}
	out := Tokens{Access: tok.AccessToken, Refresh: tok.RefreshToken, ID: t.ID, Expiry: tok.Expiry}
	if out.Refresh == "" {
		out.Refresh = t.Refresh
	}
	if raw, ok := tok.Extra("id_token").(string); ok && raw != "" {
		out.ID = raw
	}
	return out, nil
}

// VerifyAccess validates a JWT access token of the issuer (signature, expiry) whose audience
// includes one of audiences, e.g. the MCP server resource URL.
func (p *Provider) VerifyAccess(ctx context.Context, raw string, audiences []string) (Access, error) {
	d, err := p.discover(ctx)
	if err != nil {
		return Access{}, err
	}
	t, err := d.access.Verify(p.ctx(ctx), raw)
	if err != nil {
		return Access{}, fmt.Errorf("%w: %w", ErrInvalidAccessToken, err)
	}
	for _, a := range t.Audience {
		if slices.Contains(audiences, a) {
			return Access{Subject: t.Subject, Expiry: t.Expiry}, nil
		}
	}
	return Access{}, fmt.Errorf("%w: audience not accepted", ErrInvalidAccessToken)
}

// IsInvalidGrant reports whether err means the refresh token is no longer valid.
func IsInvalidGrant(err error) bool {
	var re *oauth2.RetrieveError
	if !errors.As(err, &re) {
		return false
	}
	return re.ErrorCode == "invalid_grant" || (re.Response != nil && re.Response.StatusCode == http.StatusUnauthorized)
}

// Revoke revokes the refresh token when the provider supports RFC 7009 (best effort).
func (p *Provider) Revoke(ctx context.Context, refresh string) error {
	d, err := p.discover(ctx)
	if err != nil || d.revocation == "" || refresh == "" {
		return err
	}
	form := url.Values{"token": {refresh}, "token_type_hint": {"refresh_token"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.revocation, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(url.QueryEscape(p.cfg.ClientID), url.QueryEscape(p.cfg.ClientSecret))
	res, err := p.hc.Do(req)
	if err != nil {
		return fmt.Errorf("oidcauth: revoke: %w", err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("oidcauth: revoke: status %d", res.StatusCode)
	}
	return nil
}

// EndSessionURL returns the RP-initiated logout URL, or "" when unsupported.
func (p *Provider) EndSessionURL(ctx context.Context, idToken string) string {
	d, err := p.discover(ctx)
	if err != nil || d.endSession == "" {
		return ""
	}
	q := url.Values{"client_id": {p.cfg.ClientID}, "post_logout_redirect_uri": {p.cfg.PostLogoutRedirectURL}}
	if idToken != "" {
		q.Set("id_token_hint", idToken)
	}
	sep := "?"
	if strings.Contains(d.endSession, "?") {
		sep = "&"
	}
	return d.endSession + sep + q.Encode()
}
