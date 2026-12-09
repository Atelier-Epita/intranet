package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	sdkauth "github.com/modelcontextprotocol/go-sdk/auth"

	"github.com/Atelier-Epita/intranet/services/mcp/internal/gateway"
)

const (
	apiKey   = "atl_ab12_secretsecretsecret"
	audience = "https://mcp.example.org/mcp"
)

type issuer struct {
	*httptest.Server
	key *rsa.PrivateKey
}

func newIssuer(t *testing.T) *issuer {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	is := &issuer{key: key}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer": is.URL, "jwks_uri": is.URL + "/jwks", "authorization_endpoint": is.URL + "/auth",
			"token_endpoint": is.URL + "/token", "id_token_signing_alg_values_supported": []string{"RS256"},
		})
	})
	mux.HandleFunc("/jwks", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "k1", Algorithm: "RS256", Use: "sig"}}})
	})
	is.Server = httptest.NewServer(mux)
	t.Cleanup(is.Close)
	return is
}

func (is *issuer) token(t *testing.T, claims map[string]any) string {
	t.Helper()
	sig, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: jose.JSONWebKey{Key: is.key, KeyID: "k1"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	payload, _ := json.Marshal(claims)
	jws, err := sig.Sign(payload)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := jws.CompactSerialize()
	return s
}

func (is *issuer) claims(aud string, exp time.Time) map[string]any {
	return map[string]any{"iss": is.URL, "sub": "user-1", "aud": aud, "exp": exp.Unix(), "iat": time.Now().Unix(), "scope": "openid mcp"}
}

type prober struct {
	res   gateway.Response
	err   error
	calls int
	got   gateway.Caller
}

func (p *prober) Do(_ context.Context, c gateway.Caller, r gateway.Request) (gateway.Response, error) {
	p.calls++
	p.got = c
	if r.Path != probePath {
		return gateway.Response{}, errors.New("unexpected path " + r.Path)
	}
	return p.res, p.err
}

func httpRequest() *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	r.Header.Set("X-Forwarded-For", "198.51.100.4")
	return r
}

func TestJWT(t *testing.T) {
	is := newIssuer(t)
	v := New(Options{IssuerURL: is.URL, Audience: audience})
	tok := is.token(t, is.claims(audience, time.Now().Add(time.Hour)))
	info, err := v.Verify(context.Background(), tok, httpRequest())
	if err != nil {
		t.Fatal(err)
	}
	if info.UserID != "user-1" || len(info.Scopes) != 2 || info.Extra[TokenKey] != tok {
		t.Errorf("info = %+v", info)
	}
	for name, claims := range map[string]map[string]any{
		"wrong audience": is.claims("https://other/mcp", time.Now().Add(time.Hour)),
		"expired":        is.claims(audience, time.Now().Add(-time.Hour)),
	} {
		if _, err := v.Verify(context.Background(), is.token(t, claims), httpRequest()); !errors.Is(err, sdkauth.ErrInvalidToken) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestJWTDisabledOrIssuerDown(t *testing.T) {
	is := newIssuer(t)
	tok := is.token(t, is.claims(audience, time.Now().Add(time.Hour)))
	if _, err := New(Options{}).Verify(context.Background(), tok, httpRequest()); !errors.Is(err, sdkauth.ErrInvalidToken) {
		t.Errorf("OAuth disabled: err = %v", err)
	}
	down := httptest.NewServer(http.NotFoundHandler())
	down.Close()
	_, err := New(Options{IssuerURL: down.URL, Audience: audience}).Verify(context.Background(), tok, httpRequest())
	if err == nil || errors.Is(err, sdkauth.ErrInvalidToken) {
		t.Errorf("issuer down must be a server error, got %v", err)
	}
}

func TestAPIKeyValidatedByGatewayAndCached(t *testing.T) {
	p := &prober{res: gateway.Response{Status: http.StatusOK}}
	v := New(Options{Gateway: p, CacheTTL: time.Minute})
	for range 2 {
		info, err := v.Verify(context.Background(), apiKey, httpRequest())
		if err != nil || info.Extra[TokenKey] != apiKey || info.Expiration.IsZero() {
			t.Fatalf("info = %+v, err = %v", info, err)
		}
	}
	if p.calls != 1 || p.got != (gateway.Caller{Token: apiKey, ForwardedFor: "198.51.100.4"}) {
		t.Errorf("calls = %d, caller = %+v", p.calls, p.got)
	}
	v.now = func() time.Time { return time.Now().Add(2 * time.Minute) }
	if _, err := v.Verify(context.Background(), apiKey, httpRequest()); err != nil || p.calls != 2 {
		t.Errorf("expired cache entry must be revalidated: calls = %d, err = %v", p.calls, err)
	}
}

func TestAPIKeyRejections(t *testing.T) {
	cases := map[string]struct {
		p       *prober
		invalid bool
	}{
		"unauthorized": {&prober{res: gateway.Response{Status: 401}}, true},
		"forbidden":    {&prober{res: gateway.Response{Status: 403}}, true},
		"server error": {&prober{res: gateway.Response{Status: 503}}, false},
		"unreachable":  {&prober{err: errors.New("dial")}, false},
	}
	for name, c := range cases {
		v := New(Options{Gateway: c.p})
		_, err := v.Verify(context.Background(), apiKey, httpRequest())
		if err == nil || errors.Is(err, sdkauth.ErrInvalidToken) != c.invalid {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestDevTokensAndUnsupported(t *testing.T) {
	dev := "AbCdEfGhIjKlMnOpQrStUvWxYz0123456789_-abcd"
	p := &prober{res: gateway.Response{Status: http.StatusOK}}
	if _, err := New(Options{Gateway: p}).Verify(context.Background(), dev, httpRequest()); !errors.Is(err, sdkauth.ErrInvalidToken) {
		t.Errorf("dev token without MCP_DEV_TOKENS: err = %v", err)
	}
	if _, err := New(Options{Gateway: p, DevTokens: true}).Verify(context.Background(), dev, httpRequest()); err != nil {
		t.Errorf("dev token: %v", err)
	}
	if _, err := New(Options{Gateway: p}).Verify(context.Background(), "garbage", httpRequest()); !errors.Is(err, sdkauth.ErrInvalidToken) {
		t.Errorf("garbage: err = %v", err)
	}
}

func TestCacheBounded(t *testing.T) {
	v := New(Options{CacheTTL: time.Minute})
	exp := time.Now().Add(time.Minute)
	for i := range maxCache + 1 {
		v.store([32]byte{byte(i), byte(i >> 8)}, exp)
	}
	if len(v.cache) != 1 {
		t.Errorf("cache size = %d", len(v.cache))
	}
	New(Options{}).store([32]byte{}, exp)
}

func TestToken(t *testing.T) {
	if _, err := Token(nil); err == nil {
		t.Error("nil token info accepted")
	}
	if _, err := Token(&sdkauth.TokenInfo{}); err == nil {
		t.Error("missing token accepted")
	}
	if tok, err := Token(&sdkauth.TokenInfo{Extra: map[string]any{TokenKey: "x"}}); err != nil || tok != "x" {
		t.Errorf("Token = %q, %v", tok, err)
	}
}
