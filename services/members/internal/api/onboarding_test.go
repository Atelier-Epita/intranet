package api_test

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/members/internal/api"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
)

func TestOnboardingAPI(t *testing.T) {
	h := newHarness(t)
	h.authz.grant(admin, api.PermUpdate)
	const mine, svc = "/v1/members/me/onboarding", "X-Test-Kind"
	in := member.Onboarding{FirstName: "Zoé", LastName: "Roux", PersonalEmail: "zoe@x.org", Phone: "0102030405"}

	var v member.View
	h.expect(h.req(http.MethodGet, "/v1/members/me", "u1", nil), http.StatusOK, &v)
	if !v.OnboardingRequired {
		t.Fatalf("me: %+v", v)
	}
	h.expect(h.req(http.MethodPut, mine, "u1", []byte("{")), http.StatusBadRequest, nil)
	h.expect(h.req(http.MethodPut, mine, "svc", in, svc, string(principal.KindService)), http.StatusForbidden, nil)
	v = member.View{}
	h.expect(h.req(http.MethodPut, mine, "u1", in), http.StatusOK, &v)
	if v.OnboardingRequired || v.FirstName != "Zoé" {
		t.Fatalf("complete: %+v", v)
	}
	h.expect(h.req(http.MethodPut, mine, "u1", in), http.StatusConflict, nil)

	h.expect(h.req(http.MethodPost, "/v1/members/u1/onboarding", "u1", nil), http.StatusForbidden, nil)
	h.expect(h.req(http.MethodPost, "/v1/members/u1/onboarding", admin, nil), http.StatusOK, &v)
	if !v.OnboardingRequired {
		t.Fatalf("request: %+v", v)
	}
}

func TestAuthorizeAttachment(t *testing.T) {
	h := newHarness(t)
	const path, own = "/internal/v1/attachments/authorize", "atl:members:*:member/u1"
	for _, c := range []struct {
		user, kind, owner, action string
		status                    int
	}{
		{"u1", "user", own, "write", http.StatusNoContent},
		{"u2", "user", own, "write", http.StatusForbidden},
		{"u2", "user", own, "read", http.StatusNoContent},
		{"svc", "service", own, "read", http.StatusForbidden},
		{"u1", "user", "atl:members:*:training/u1", "write", http.StatusNotFound},
		{"u1", "user", "nope", "read", http.StatusNotFound},
		{"u1", "user", own, "delete", http.StatusUnprocessableEntity},
		{"", "", own, "read", http.StatusUnauthorized},
	} {
		w := h.req(http.MethodPost, path, c.user, map[string]any{"owner": c.owner, "parents": []string{}, "action": c.action}, "X-Test-Kind", c.kind)
		if w.Code != c.status {
			t.Errorf("%+v: %d %s", c, w.Code, w.Body)
		}
	}
}
