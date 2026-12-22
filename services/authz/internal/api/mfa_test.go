package api_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/mfa/mfatest"
	"github.com/Atelier-Epita/intranet/services/authz/internal/testenv"
)

func totpCode(t *testing.T, secret string) string {
	t.Helper()
	c, err := totp.GenerateCodeCustom(secret, time.Now(), totp.ValidateOpts{Period: 30, Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestMFA(t *testing.T) {
	c, _ := setup(t)
	user := &principal.Principal{ID: "mfa-user", Kind: principal.KindUser}
	userSU := &principal.Principal{ID: "mfa-user", Kind: principal.KindUser, ACR: "passkey", AuthTime: time.Now()}
	stale := &principal.Principal{ID: "mfa-user", Kind: principal.KindUser, ACR: "passkey", AuthTime: time.Now().Add(-time.Hour)}
	if code, _ := c.do(someKey, http.MethodGet, "/v1/authz/me/mfa", nil); code != http.StatusForbidden {
		t.Fatalf("api key: %d", code)
	}
	if code, _ := c.do(nil, http.MethodGet, "/v1/authz/me/mfa", nil); code != http.StatusUnauthorized {
		t.Fatalf("anonymous: %d", code)
	}

	// The first factor only needs a session.
	code, out := c.do(user, http.MethodPost, "/v1/authz/me/mfa/totp", map[string]any{"name": "Phone"})
	secret, _ := out["secret"].(string)
	if code != http.StatusCreated || out["id"] == nil || secret == "" || !strings.HasPrefix(out["otpauth_uri"].(string), "otpauth://totp/") {
		t.Fatalf("create totp: %d %v", code, out)
	}
	id := out["id"].(string)
	if code, out := c.do(user, http.MethodGet, "/v1/authz/me/mfa", nil); code != http.StatusOK || len(items(out)) != 0 {
		t.Fatalf("pending listed: %d %v", code, out)
	}
	if code, out := c.do(user, http.MethodPost, "/v1/authz/me/mfa/totp/"+id+"/confirm", map[string]any{"code": "000000"}); code != http.StatusUnprocessableEntity || out["code"] != "validation_failed" {
		t.Fatalf("wrong code: %d %v", code, out)
	}
	code, out = c.do(user, http.MethodPost, "/v1/authz/me/mfa/totp/"+id+"/confirm", map[string]any{"code": totpCode(t, secret)})
	if code != http.StatusOK || out["id"] != id || out["kind"] != "totp" || out["name"] != "Phone" || out["secret"] != nil {
		t.Fatalf("confirm: %d %v", code, out)
	}
	if code, out := c.do(user, http.MethodGet, "/v1/authz/me/mfa", nil); code != http.StatusOK || len(items(out)) != 1 {
		t.Fatalf("list: %d %v", code, out)
	}

	// Further factors and deletions need a fresh step-up.
	for _, p := range []*principal.Principal{user, stale} {
		if code, out := c.do(p, http.MethodPost, "/v1/authz/me/mfa/totp", map[string]any{"name": "Tablet"}); code != http.StatusForbidden || out["code"] != "step_up_required" {
			t.Fatalf("second totp without step-up: %d %v", code, out)
		}
	}
	if code, out := c.do(user, http.MethodPost, "/v1/authz/me/mfa/webauthn/begin", map[string]any{"name": "Key"}); code != http.StatusForbidden || out["code"] != "step_up_required" {
		t.Fatalf("webauthn without step-up: %d %v", code, out)
	}
	code, out = c.do(userSU, http.MethodPost, "/v1/authz/me/mfa/webauthn/begin", map[string]any{"name": "Key"})
	opts, _ := out["options"].(map[string]any)
	if code != http.StatusOK || out["challenge_id"] == nil || opts["challenge"] == nil || opts["rp"].(map[string]any)["id"] != testenv.RPID {
		t.Fatalf("begin: %d %v", code, out)
	}
	raw, _ := json.Marshal(opts)
	key := mfatest.New(testenv.RPID, testenv.Origin)
	finish := map[string]any{"challenge_id": out["challenge_id"], "credential": json.RawMessage(key.Register(mfatest.Challenge(raw)))}
	if code, _ := c.do(user, http.MethodPost, "/v1/authz/me/mfa/webauthn/finish", finish); code != http.StatusForbidden {
		t.Fatalf("finish without step-up: %d", code)
	}
	code, out = c.do(userSU, http.MethodPost, "/v1/authz/me/mfa/webauthn/finish", finish)
	if code != http.StatusCreated || out["kind"] != "webauthn" || out["name"] != "Key" {
		t.Fatalf("finish: %d %v", code, out)
	}
	keyID := out["id"].(string)
	if code, out := c.do(user, http.MethodGet, "/v1/authz/me/mfa?limit=1", nil); code != http.StatusOK || len(items(out)) != 1 || out["next_cursor"] == nil {
		t.Fatalf("page: %d %v", code, out)
	}
	if code, out := c.do(userSU, http.MethodPost, "/v1/authz/me/mfa/webauthn/finish", finish); code != http.StatusNotFound || out["code"] != "mfa_challenge_not_found" {
		t.Fatalf("finish replay: %d %v", code, out)
	}
	if code, _ := c.do(userSU, http.MethodPost, "/v1/authz/me/mfa/totp", map[string]any{}); code != http.StatusUnprocessableEntity {
		t.Fatalf("missing name: %d", code)
	}

	if code, out := c.do(user, http.MethodDelete, "/v1/authz/me/mfa/"+keyID, nil); code != http.StatusForbidden || out["code"] != "step_up_required" {
		t.Fatalf("delete without step-up: %d %v", code, out)
	}
	if code, _ := c.do(member, http.MethodDelete, "/v1/authz/me/mfa/"+keyID, nil); code != http.StatusForbidden {
		t.Fatalf("delete by another user: %d", code)
	}
	memberSU := &principal.Principal{ID: member.ID, Kind: principal.KindUser, ACR: "passkey", AuthTime: time.Now()}
	if code, _ := c.do(memberSU, http.MethodDelete, "/v1/authz/me/mfa/"+keyID, nil); code != http.StatusNotFound {
		t.Fatalf("delete factor of another user: %d", code)
	}
	if code, _ := c.do(userSU, http.MethodDelete, "/v1/authz/me/mfa/"+keyID, nil); code != http.StatusNoContent {
		t.Fatalf("delete: %d", code)
	}
	if code, out := c.do(userSU, http.MethodDelete, "/v1/authz/me/mfa/"+keyID, nil); code != http.StatusNotFound || out["code"] != "mfa_factor_not_found" {
		t.Fatalf("delete twice: %d %v", code, out)
	}
}

// TestMFABearer: a bearer token (MCP connector) lists the factors of its user but never changes them.
func TestMFABearer(t *testing.T) {
	c, _ := setup(t)
	user := &principal.Principal{ID: "mfa-bearer", Kind: principal.KindUser}
	bearer := &principal.Principal{ID: user.ID, Kind: principal.KindUser, Bearer: true, ACR: "passkey", AuthTime: time.Now()}
	const base = "/v1/authz/me/mfa"
	_, out := c.do(user, http.MethodPost, base+"/totp", map[string]any{"name": "Phone"})
	id, secret := out["id"].(string), out["secret"].(string)
	for _, tc := range []struct {
		method, path string
		body         any
	}{
		{http.MethodPost, "/totp", map[string]any{"name": "Evil"}},
		{http.MethodPost, "/totp/" + id + "/confirm", map[string]any{"code": totpCode(t, secret)}},
		{http.MethodPost, "/webauthn/begin", map[string]any{"name": "Evil"}},
		{http.MethodPost, "/webauthn/finish", map[string]any{}},
		{http.MethodDelete, "/" + id, nil},
	} {
		if code, out := c.do(bearer, tc.method, base+tc.path, tc.body); code != http.StatusForbidden || out["code"] != "forbidden" {
			t.Errorf("%s %s: %d %v", tc.method, tc.path, code, out)
		}
	}
	if code, _ := c.do(bearer, http.MethodGet, base, nil); code != http.StatusOK {
		t.Errorf("list: %d", code)
	}
	if code, _ := c.do(user, http.MethodPost, base+"/totp/"+id+"/confirm", map[string]any{"code": totpCode(t, secret)}); code != http.StatusOK {
		t.Errorf("session: %d", code)
	}
}
