// Package fakeoidc is an in-memory OpenID provider for tests (discovery, JWKS,
// authorize with PKCE, token, revocation, end session).
package fakeoidc

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type grant struct {
	challenge, nonce string
}

// Provider is a fake OIDC provider.
type Provider struct {
	*httptest.Server
	key *rsa.PrivateKey

	mu sync.Mutex
	// Subject, Email, Name and ACR are put in issued ID tokens.
	Subject, Email, Name, ACR string
	// ClientID and ClientSecret are the accepted client credentials.
	ClientID, ClientSecret string
	// ExpiresIn is the access token lifetime in seconds.
	ExpiresIn int
	// FailRefresh makes refresh grants fail with invalid_grant.
	FailRefresh bool
	// OnRefresh, when set, runs before a refresh grant is answered.
	OnRefresh func()
	// Revoked lists revoked tokens.
	Revoked []string
	codes   map[string]grant
	seq     int
}

// New starts a provider.
func New() *Provider {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	p := &Provider{key: key, Subject: "11111111-1111-4111-8111-111111111111", Email: "ada@example.org",
		Name: "Ada", ACR: "1", ClientID: "intranet", ClientSecret: "secret",
		ExpiresIn: 300, codes: map[string]grant{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", p.discovery)
	mux.HandleFunc("GET /jwks", p.jwks)
	mux.HandleFunc("GET /auth", p.authorize)
	mux.HandleFunc("POST /token", p.token)
	mux.HandleFunc("POST /revoke", p.revoke)
	p.Server = httptest.NewServer(mux)
	return p
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (p *Provider) discovery(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"issuer": p.URL, "authorization_endpoint": p.URL + "/auth", "token_endpoint": p.URL + "/token",
		"jwks_uri": p.URL + "/jwks", "end_session_endpoint": p.URL + "/logout", "revocation_endpoint": p.URL + "/revoke",
		"id_token_signing_alg_values_supported": []string{"RS256"},
	})
}

func (p *Provider) jwks(w http.ResponseWriter, _ *http.Request) {
	pub := p.key.PublicKey
	writeJSON(w, http.StatusOK, map[string]any{"keys": []map[string]string{{
		"kty": "RSA", "alg": "RS256", "use": "sig", "kid": "k1",
		"n": base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
		"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
	}}})
}

// authorize immediately "logs the user in" and redirects back with a code.
func (p *Provider) authorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Get("code_challenge_method") != "S256" || q.Get("client_id") != p.ClientID {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	p.mu.Lock()
	p.seq++
	code := "code-" + time.Now().Format("150405.000000000") + string(rune('a'+p.seq%26))
	p.codes[code] = grant{challenge: q.Get("code_challenge"), nonce: q.Get("nonce")}
	p.mu.Unlock()
	u, _ := url.Parse(q.Get("redirect_uri"))
	back := u.Query()
	back.Set("code", code)
	back.Set("state", q.Get("state"))
	u.RawQuery = back.Encode()
	http.Redirect(w, r, u.String(), http.StatusFound) //nolint:gosec // test-only fake provider
}

func (p *Provider) token(w http.ResponseWriter, r *http.Request) {
	id, secret, ok := r.BasicAuth()
	if !ok {
		id, secret = r.FormValue("client_id"), r.FormValue("client_secret")
	}
	if id != p.ClientID || secret != p.ClientSecret {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid_client"})
		return
	}
	if p.OnRefresh != nil && r.FormValue("grant_type") == "refresh_token" {
		p.OnRefresh()
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	switch r.FormValue("grant_type") {
	case "authorization_code":
		g, ok := p.codes[r.FormValue("code")]
		delete(p.codes, r.FormValue("code"))
		sum := sha256.Sum256([]byte(r.FormValue("code_verifier")))
		if !ok || base64.RawURLEncoding.EncodeToString(sum[:]) != g.challenge {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_grant"})
			return
		}
		writeJSON(w, http.StatusOK, p.tokens(g.nonce))
	case "refresh_token":
		if p.FailRefresh || r.FormValue("refresh_token") == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_grant"})
			return
		}
		writeJSON(w, http.StatusOK, p.tokens(""))
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unsupported_grant_type"})
	}
}

func (p *Provider) tokens(nonce string) map[string]any {
	now := time.Now()
	claims := jwt.MapClaims{
		"iss": p.URL, "sub": p.Subject, "aud": p.ClientID, "iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
		"auth_time": now.Unix(), "acr": p.ACR, "email": p.Email, "name": p.Name, "preferred_username": "ada", "locale": "en",
	}
	if nonce != "" {
		claims["nonce"] = nonce
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tok.Header["kid"] = "k1"
	idt, err := tok.SignedString(p.key)
	if err != nil {
		panic(err)
	}
	return map[string]any{
		"access_token": "at-" + now.Format(time.RFC3339Nano), "refresh_token": "rt-" + now.Format(time.RFC3339Nano),
		"id_token": idt, "token_type": "Bearer", "expires_in": p.ExpiresIn,
	}
}

// AccessToken signs a JWT access token of the provider for aud, valid for ttl (negative: expired).
func (p *Provider) AccessToken(aud string, ttl time.Duration) string {
	now := time.Now()
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"iss": p.URL, "sub": p.Subject, "aud": aud, "iat": now.Unix(), "exp": now.Add(ttl).Unix(), "acr": "passkey",
	})
	tok.Header["kid"] = "k1"
	s, err := tok.SignedString(p.key)
	if err != nil {
		panic(err)
	}
	return s
}

func (p *Provider) revoke(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	p.Revoked = append(p.Revoked, r.FormValue("token"))
	p.mu.Unlock()
	w.WriteHeader(http.StatusOK)
}
