package api_test

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/api"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/testutil"
)

const (
	challengePath = "/v1/auth/step-up/challenge"
	verifyPath    = "/v1/auth/step-up/verify"
)

func problemCode(t *testing.T, w *testutil.Recorder) string {
	t.Helper()
	return decode[map[string]any](t, w)["code"].(string)
}

func TestStepUp(t *testing.T) {
	e := newEnv(t, nil)
	if w := e.do(http.MethodPost, challengePath, "", nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous challenge: %d", w.Code)
	}
	if w := e.do(http.MethodPost, verifyPath, `{"kind":"totp","code":"123456"}`, nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous verify: %d", w.Code)
	}
	e.oidcLogin("/v1/auth/login")
	if w := e.do(http.MethodPost, challengePath, "", nil); w.Code != http.StatusConflict || problemCode(t, w) != "mfa_not_enrolled" {
		t.Fatalf("not enrolled challenge: %d %s", w.Code, w.Body)
	}
	if w := e.do(http.MethodPost, verifyPath, `{"kind":"totp","code":"123456"}`, nil); w.Code != http.StatusConflict {
		t.Fatalf("not enrolled verify: %d", w.Code)
	}

	e.authz.SetStepUp(testutil.StepUp{TOTP: true, WebAuthn: true, Code: "123456", ChallengeID: "ch1"})
	w := e.do(http.MethodPost, challengePath, "", nil)
	ch := decode[api.StepUpChallenge](t, w)
	if w.Code != http.StatusOK || !slices.Equal(ch.Methods, []string{"webauthn", "totp"}) || ch.WebAuthn == nil ||
		ch.WebAuthn.ChallengeID != "ch1" || string(ch.WebAuthn.Options) != `{"challenge":"abc"}` {
		t.Fatalf("challenge: %d %s", w.Code, w.Body)
	}
	state, tok := e.authz.StepUpState()
	if p, err := e.verifier.Verify(tok); err != nil || p.Kind != principal.KindService || p.ID != api.ServiceID || state.LastUser != e.idp.Subject {
		t.Fatalf("authz call: %+v %v %s", p, err, state.LastUser)
	}

	for _, body := range []string{`{"kind":"sms"}`, `{"kind":"webauthn","challenge_id":"ch1"}`, `{"kind":"webauthn","credential":{}}`, `{"kind":"totp"}`} {
		if w := e.do(http.MethodPost, verifyPath, body, nil); w.Code != http.StatusUnprocessableEntity {
			t.Fatalf("%s: %d", body, w.Code)
		}
	}
	if w := e.do(http.MethodPost, verifyPath, `{"kind":"totp","code":"123456"}`, map[string]string{"Origin": "https://evil.example"}); w.Code != http.StatusForbidden {
		t.Fatalf("CSRF: %d", w.Code)
	}
	before := e.cookie
	if w := e.do(http.MethodPost, verifyPath, `{"kind":"totp","code":"000000"}`, nil); w.Code != http.StatusForbidden || problemCode(t, w) != "mfa_invalid" || e.cookie != before {
		t.Fatalf("wrong code: %d %s", w.Code, w.Body)
	}
	e.do(http.MethodGet, "/v1/members", "", nil)
	if p := e.upstreamPrincipal(); p.SteppedUp("passkey", 15*time.Minute, time.Now()) {
		t.Fatal("stepped up before verification")
	}
	if w := e.do(http.MethodPost, verifyPath, `{"kind":"totp","code":"123456"}`, nil); w.Code != http.StatusNoContent || e.cookie == before || e.cookie == "" {
		t.Fatalf("totp: %d %s", w.Code, w.Body)
	}
	e.do(http.MethodGet, "/v1/members", "", nil)
	if p := e.upstreamPrincipal(); !p.SteppedUp("passkey", 15*time.Minute, time.Now()) || p.ID != e.idp.Subject {
		t.Fatalf("principal after step-up: %+v", p)
	}
	if w := e.do(http.MethodPost, verifyPath, `{"kind":"webauthn","challenge_id":"ch1","credential":{"id":"x"}}`, nil); w.Code != http.StatusNoContent {
		t.Fatalf("webauthn: %d %s", w.Code, w.Body)
	}

	e.authz.SetStepUp(testutil.StepUp{TOTP: true, Locked: true})
	w = e.do(http.MethodPost, verifyPath, `{"kind":"totp","code":"123456"}`, nil)
	if w.Code != http.StatusTooManyRequests || problemCode(t, w) != "mfa_locked" || w.Header().Get("Retry-After") != "300" {
		t.Fatalf("locked: %d %s", w.Code, w.Body)
	}
	evs := e.waitMessages("gateway.session.v1", 5)
	data := func(i int) map[string]any { return evs[i]["data"].(map[string]any) }
	if evs[1]["type"] != "gateway.session.failed" || data(1)["reason"] != "step_up_failed" || data(1)["step_up"] != true ||
		evs[2]["type"] != "gateway.session.created" || data(2)["step_up"] != true || data(4)["reason"] != "step_up_locked" {
		t.Fatalf("events: %v", evs)
	}

	e.authz.Fail.Store(true)
	if w := e.do(http.MethodPost, challengePath, "", nil); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("authz down challenge: %d", w.Code)
	}
	if w := e.do(http.MethodPost, verifyPath, `{"kind":"totp","code":"123456"}`, nil); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("authz down verify: %d", w.Code)
	}
}
