package fakeoidc_test

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v5"

	"github.com/Atelier-Epita/intranet/services/gateway/internal/testutil/fakeoidc"
)

var noFollow = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

const verifier = "verifier-verifier-verifier-verifier-verifier"

func challenge() string {
	s := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(s[:])
}

func start(t *testing.T) *fakeoidc.Provider {
	t.Helper()
	p := fakeoidc.New()
	t.Cleanup(p.Close)
	return p
}

// authorize returns the code issued by the authorization endpoint, or "" with its status.
func authorize(t *testing.T, p *fakeoidc.Provider, q url.Values) (string, int) {
	t.Helper()
	res, err := noFollow.Get(p.URL + "/auth?" + q.Encode())
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	loc, _ := url.Parse(res.Header.Get("Location"))
	if loc.Query().Get("state") != q.Get("state") {
		t.Fatalf("state not echoed: %s", loc)
	}
	return loc.Query().Get("code"), res.StatusCode
}

func authQuery(extra map[string]string) url.Values {
	q := url.Values{"client_id": {"intranet"}, "redirect_uri": {"http://gw/cb"}, "state": {"st"}, "nonce": {"n1"},
		"code_challenge": {challenge()}, "code_challenge_method": {"S256"}}
	for k, v := range extra {
		q.Set(k, v)
	}
	return q
}

// token posts form to the token endpoint and returns the status and decoded body.
func token(t *testing.T, p *fakeoidc.Provider, form url.Values, basic bool) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, p.URL+"/token", strings.NewReader(form.Encode())) //nolint:noctx // test
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if basic {
		req.SetBasicAuth("intranet", "secret")
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func TestDiscoveryAndKeys(t *testing.T) {
	p := start(t)
	var d map[string]any
	res, err := http.Get(p.URL + "/.well-known/openid-configuration") //nolint:noctx // test
	if err != nil {
		t.Fatal(err)
	}
	_ = json.NewDecoder(res.Body).Decode(&d)
	_ = res.Body.Close()
	if d["issuer"] != p.URL || d["token_endpoint"] != p.URL+"/token" || d["revocation_endpoint"] != p.URL+"/revoke" {
		t.Fatalf("discovery: %v", d)
	}
	var jwks struct {
		Keys []map[string]string `json:"keys"`
	}
	res, err = http.Get(p.URL + "/jwks") //nolint:noctx // test
	if err != nil {
		t.Fatal(err)
	}
	_ = json.NewDecoder(res.Body).Decode(&jwks)
	_ = res.Body.Close()
	if len(jwks.Keys) != 1 || jwks.Keys[0]["kid"] != "k1" || jwks.Keys[0]["n"] == "" {
		t.Fatalf("jwks: %+v", jwks)
	}
}

func TestAuthorizationCode(t *testing.T) {
	p := start(t)
	code, status := authorize(t, p, authQuery(map[string]string{"acr_values": "passkey"}))
	if status != http.StatusFound || code == "" {
		t.Fatalf("authorize: %d", status)
	}
	st, out := token(t, p, url.Values{"grant_type": {"authorization_code"}, "code": {code}, "code_verifier": {verifier}}, true)
	if st != http.StatusOK || out["refresh_token"] == "" {
		t.Fatalf("token: %d %v", st, out)
	}
	claims := jwt.MapClaims{}
	if _, _, err := jwt.NewParser().ParseUnverified(out["id_token"].(string), claims); err != nil {
		t.Fatal(err)
	}
	if claims["sub"] != p.Subject || claims["nonce"] != "n1" || claims["acr"] != "passkey" || claims["aud"] != "intranet" {
		t.Fatalf("claims: %v", claims)
	}
	if st, _ := token(t, p, url.Values{"grant_type": {"authorization_code"}, "code": {code}, "code_verifier": {verifier}}, true); st != http.StatusBadRequest {
		t.Fatalf("code reused: %d", st)
	}
}

func TestRejections(t *testing.T) {
	p := start(t)
	for name, q := range map[string]url.Values{
		"plain challenge": authQuery(map[string]string{"code_challenge_method": "plain"}),
		"unknown client":  authQuery(map[string]string{"client_id": "other"}),
	} {
		res, err := http.Get(p.URL + "/auth?" + q.Encode()) //nolint:noctx // test
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != http.StatusBadRequest {
			t.Fatalf("%s: %d", name, res.StatusCode)
		}
	}
	code, _ := authorize(t, p, authQuery(nil))
	for name, tc := range map[string]struct {
		form  url.Values
		basic bool
		want  string
	}{
		"bad secret":       {url.Values{"grant_type": {"refresh_token"}, "client_id": {"intranet"}, "client_secret": {"x"}}, false, "invalid_client"},
		"wrong verifier":   {url.Values{"grant_type": {"authorization_code"}, "code": {code}, "code_verifier": {"other"}}, true, "invalid_grant"},
		"no refresh token": {url.Values{"grant_type": {"refresh_token"}}, true, "invalid_grant"},
		"unknown grant":    {url.Values{"grant_type": {"password"}}, true, "unsupported_grant_type"},
	} {
		if st, out := token(t, p, tc.form, tc.basic); st < 400 || out["error"] != tc.want {
			t.Fatalf("%s: %d %v", name, st, out)
		}
	}
}

func TestRefreshAndRevoke(t *testing.T) {
	p := start(t)
	form := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {"rt"}, "client_id": {"intranet"}, "client_secret": {"secret"}}
	if st, out := token(t, p, form, false); st != http.StatusOK || out["access_token"] == "" {
		t.Fatalf("refresh: %d %v", st, out)
	}
	p.FailRefresh = true
	if st, out := token(t, p, form, false); st != http.StatusBadRequest || out["error"] != "invalid_grant" {
		t.Fatalf("failed refresh: %d %v", st, out)
	}
	res, err := http.PostForm(p.URL+"/revoke", url.Values{"token": {"rt"}}) //nolint:noctx // test
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK || len(p.Revoked) != 1 || p.Revoked[0] != "rt" {
		t.Fatalf("revoke: %d %v", res.StatusCode, p.Revoked)
	}
}
