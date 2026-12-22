package api_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/services/members/internal/api"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
)

func TestOnboardingAPI(t *testing.T) {
	h := newHarness(t)
	h.grant(admin, api.PermUpdate)
	const mine = "/v1/members/me/onboarding"
	in := member.Onboarding{FirstName: "Zoé", LastName: "Roux", PersonalEmail: "zoe@x.org", Phone: "0102030405"}

	var v member.View
	h.Expect(h.Call(http.MethodGet, "/v1/members/me", "u1", nil), http.StatusOK, &v)
	if !v.OnboardingRequired {
		t.Fatalf("me: %+v", v)
	}
	h.Expect(h.Call(http.MethodPut, mine, "u1", strings.NewReader("{")), http.StatusBadRequest, nil)
	h.Expect(h.Call(http.MethodPut, mine, "svc", in), http.StatusForbidden, nil)
	v = member.View{}
	h.Expect(h.Call(http.MethodPut, mine, "u1", in), http.StatusOK, &v)
	if v.OnboardingRequired || v.FirstName != "Zoé" {
		t.Fatalf("complete: %+v", v)
	}
	h.Expect(h.Call(http.MethodPut, mine, "u1", in), http.StatusConflict, nil)

	h.Expect(h.Call(http.MethodPost, "/v1/members/u1/onboarding", "u1", nil), http.StatusForbidden, nil)
	h.Expect(h.Call(http.MethodPost, "/v1/members/u1/onboarding", admin, nil), http.StatusOK, &v)
	if !v.OnboardingRequired {
		t.Fatalf("request: %+v", v)
	}
}

func TestAuthorizeAttachment(t *testing.T) {
	h := newHarness(t)
	const path, own = "/internal/v1/attachments/authorize", "atl:members:*:member/u1"
	for _, c := range []struct {
		user, owner, action string
		status              int
	}{
		{"u1", own, "write", http.StatusNoContent},
		{"u2", own, "write", http.StatusForbidden},
		{"u2", own, "read", http.StatusNoContent},
		{"svc", own, "read", http.StatusForbidden},
		{"u1", "atl:members:*:training/u1", "write", http.StatusNotFound},
		{"u1", "nope", "read", http.StatusNotFound},
		{"u1", own, "delete", http.StatusUnprocessableEntity},
		{"", own, "read", http.StatusUnauthorized},
	} {
		w := h.Call(http.MethodPost, path, c.user, map[string]any{"owner": c.owner, "parents": []string{}, "action": c.action})
		if w.Code != c.status {
			t.Errorf("%+v: %d %s", c, w.Code, w.Body)
		}
	}
}
