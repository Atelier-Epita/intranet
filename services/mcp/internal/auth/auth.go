// Package auth validates the bearer credentials of MCP clients: OAuth access tokens issued by
// Keycloak for this resource are verified locally (issuer, audience, expiry); API keys and dev
// session tokens are validated by the gateway itself, with a short positive cache.
package auth

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	sdkauth "github.com/modelcontextprotocol/go-sdk/auth"

	"github.com/Atelier-Epita/intranet/services/mcp/internal/gateway"
)

// TokenKey is the TokenInfo.Extra key holding the raw bearer token forwarded to the gateway.
const TokenKey = "token"

// probePath is a cheap authenticated endpoint answering for users and API keys alike.
const probePath = "/v1/authz/me/permissions"

// maxCache bounds the opaque token cache; it is reset when full.
const maxCache = 10000

var (
	apiKeyFormat = regexp.MustCompile(`^atl_[A-Za-z0-9]{2,32}_[A-Za-z0-9_-]{8,256}$`)
	jwtFormat    = regexp.MustCompile(`^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$`)
	devFormat    = regexp.MustCompile(`^[A-Za-z0-9_-]{32,64}$`)
)

// Prober calls the gateway on behalf of a caller.
type Prober interface {
	Do(ctx context.Context, c gateway.Caller, r gateway.Request) (gateway.Response, error)
}

// Options configure a Verifier.
type Options struct {
	// IssuerURL enables OAuth access tokens; empty accepts only opaque tokens.
	IssuerURL string
	Audience  string
	Gateway   Prober
	CacheTTL  time.Duration
	// DevTokens accepts gateway dev login session IDs (development only).
	DevTokens bool
	// HTTPClient is used for OIDC discovery and JWKS.
	HTTPClient *http.Client
}

// Verifier checks bearer tokens.
type Verifier struct {
	opts Options
	now  func() time.Time

	mu       sync.Mutex
	verifier *oidc.IDTokenVerifier
	cache    map[[32]byte]time.Time
}

// New returns a verifier; OIDC discovery is lazy so the service starts while Keycloak is down.
func New(o Options) *Verifier {
	if o.HTTPClient == nil {
		o.HTTPClient = &http.Client{Timeout: 10 * time.Second}
	}
	return &Verifier{opts: o, now: time.Now, cache: map[[32]byte]time.Time{}}
}

// Verify implements the SDK TokenVerifier.
func (v *Verifier) Verify(ctx context.Context, token string, r *http.Request) (*sdkauth.TokenInfo, error) {
	switch {
	case apiKeyFormat.MatchString(token), v.opts.DevTokens && devFormat.MatchString(token):
		return v.opaque(ctx, token, r)
	case jwtFormat.MatchString(token) && v.opts.IssuerURL != "":
		return v.jwt(ctx, token)
	}
	return nil, fmt.Errorf("%w: unsupported token", sdkauth.ErrInvalidToken)
}

type accessClaims struct {
	Scope string `json:"scope"`
}

func (v *Verifier) jwt(ctx context.Context, token string) (*sdkauth.TokenInfo, error) {
	ver, err := v.oidcVerifier(ctx)
	if err != nil {
		return nil, err
	}
	t, err := ver.Verify(oidc.ClientContext(ctx, v.opts.HTTPClient), token)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", sdkauth.ErrInvalidToken, err)
	}
	var c accessClaims
	if err := t.Claims(&c); err != nil {
		return nil, fmt.Errorf("%w: claims: %w", sdkauth.ErrInvalidToken, err)
	}
	return &sdkauth.TokenInfo{
		Scopes: strings.Fields(c.Scope), Expiration: t.Expiry, UserID: t.Subject, Extra: map[string]any{TokenKey: token},
	}, nil
}

// oidcVerifier discovers the issuer once; the audience check is the go-oidc client ID check.
func (v *Verifier) oidcVerifier(ctx context.Context) (*oidc.IDTokenVerifier, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.verifier != nil {
		return v.verifier, nil
	}
	// The provider keeps the context for later JWKS fetches: drop cancellation.
	p, err := oidc.NewProvider(oidc.ClientContext(context.WithoutCancel(ctx), v.opts.HTTPClient), v.opts.IssuerURL)
	if err != nil {
		return nil, fmt.Errorf("auth: oidc discovery: %w", err)
	}
	v.verifier = p.Verifier(&oidc.Config{ClientID: v.opts.Audience, Now: v.now})
	return v.verifier, nil
}

// opaque validates an API key or dev token by calling the gateway with it.
func (v *Verifier) opaque(ctx context.Context, token string, r *http.Request) (*sdkauth.TokenInfo, error) {
	h := sha256.Sum256([]byte(token))
	now := v.now()
	info := &sdkauth.TokenInfo{Expiration: now.Add(max(v.opts.CacheTTL, time.Minute)), Extra: map[string]any{TokenKey: token}}
	if v.cached(h, now) {
		return info, nil
	}
	res, err := v.opts.Gateway.Do(ctx, gateway.Caller{Token: token, ForwardedFor: r.Header.Get("X-Forwarded-For")},
		gateway.Request{Method: http.MethodGet, Path: probePath})
	switch {
	case err != nil:
		return nil, err
	case res.Status == http.StatusUnauthorized || res.Status == http.StatusForbidden:
		return nil, fmt.Errorf("%w: rejected by the gateway", sdkauth.ErrInvalidToken)
	case !res.OK():
		return nil, fmt.Errorf("auth: gateway answered %d", res.Status)
	}
	v.store(h, now.Add(v.opts.CacheTTL))
	return info, nil
}

func (v *Verifier) cached(h [32]byte, now time.Time) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	exp, ok := v.cache[h]
	return ok && now.Before(exp)
}

func (v *Verifier) store(h [32]byte, exp time.Time) {
	if v.opts.CacheTTL <= 0 {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if len(v.cache) >= maxCache {
		clear(v.cache)
	}
	v.cache[h] = exp
}

// Token returns the raw bearer token of a verified request.
func Token(ti *sdkauth.TokenInfo) (string, error) {
	if ti == nil {
		return "", errors.New("auth: unauthenticated request")
	}
	t, _ := ti.Extra[TokenKey].(string)
	if t == "" {
		return "", errors.New("auth: missing token")
	}
	return t, nil
}
