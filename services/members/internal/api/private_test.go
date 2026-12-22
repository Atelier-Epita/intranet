package api_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/services/members/internal/api"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
)

// TestWritesNeverRevealPrivateData calls every write returning a member with all the write
// permissions but not members.member.read_private: private data only leaves through audited reads.
func TestWritesNeverRevealPrivateData(t *testing.T) {
	h := newHarness(t)
	h.authz.grant(admin, api.PermCreate, api.PermRead, api.PermUpdate, api.PermDelete, api.PermForceDelete)
	in := member.Input{FirstName: "Jean", LastName: "Dupont", PersonalEmail: "jean@perso.fr", Phone: "0612345678", BirthDate: "2001-02-03"}
	call := func(name, method, path string, body any, status int, out any) {
		t.Helper()
		w := h.req(method, path, admin, body)
		h.expect(w, status, out)
		for _, s := range []string{`"private"`, in.PersonalEmail, in.Phone, in.BirthDate} {
			if strings.Contains(w.Body.String(), s) {
				t.Errorf("%s reveals %s", name, s)
			}
		}
	}

	var res created
	call("create", http.MethodPost, "/v1/members", in, http.StatusCreated, &res)
	path := "/v1/members/" + res.Member.ID
	h.env.Directory.FailCreate = errNow
	call("failed create", http.MethodPost, "/v1/members", in, http.StatusAccepted, &res)
	h.env.Directory.FailCreate = nil
	call("retry", http.MethodPost, "/v1/members/provisionings/"+res.Provisioning.ID+"/retry", nil, http.StatusCreated, nil)

	call("empty update", http.MethodPatch, path, map[string]any{}, http.StatusOK, nil)
	call("update", http.MethodPatch, path, map[string]any{"poles": []string{"tech"}}, http.StatusOK, nil)
	call("bulk", http.MethodPost, "/v1/members/bulk", map[string]any{"ids": []string{res.Member.ID}, "action": "update",
		"poles": []string{"bike"}}, http.StatusOK, nil)
	call("status", http.MethodPut, path+"/status", map[string]string{"status": "board"}, http.StatusOK, nil)
	call("onboarding", http.MethodPost, path+"/onboarding", nil, http.StatusOK, nil)
	call("sync", http.MethodPost, "/v1/members/sync/"+strings.TrimPrefix(path, "/v1/members/"), nil, http.StatusOK, nil)
	call("delete", http.MethodDelete, path, nil, http.StatusOK, nil)
	call("restore", http.MethodPost, path+"/restore", nil, http.StatusOK, nil)

	h.expect(h.req(http.MethodGet, path+"?private=true", admin, nil), http.StatusForbidden, nil)
	var own member.View
	h.expect(h.req(http.MethodPatch, path, strings.TrimPrefix(path, "/v1/members/"), map[string]any{"pronouns": "il"}), http.StatusOK, &own)
	if own.Private == nil || own.Private.Phone != in.Phone {
		t.Fatalf("members see their own private data: %+v", own)
	}
}

// TestAPIKeyIsNotItsOwner: self access is for sessions, keys only have their scopes.
func TestAPIKeyIsNotItsOwner(t *testing.T) {
	h := newHarness(t)
	h.authz.grant(admin, api.PermCreate)
	jean := h.create(member.Input{FirstName: "Jean", LastName: "Dupont", Phone: "0612345678"})
	path := "/v1/members/" + jean.ID
	call := func(method, path string, body any, status int) member.View {
		t.Helper()
		var v member.View
		w := h.req(method, path, "key", body, "X-Test-Owner", jean.ID)
		h.expect(w, status, nil)
		if status != http.StatusOK {
			return v
		}
		h.expect(w, status, &v)
		if !strings.Contains(path, "private=true") && strings.Contains(w.Body.String(), "0612345678") {
			t.Errorf("%s %s reveals private data", method, path)
		}
		return v
	}

	if v := call(http.MethodGet, "/v1/members/me", nil, http.StatusOK); v.ID != jean.ID || v.DisplayName != "Jean Dupont" {
		t.Fatalf("me: %+v", v)
	}
	onboarding := member.Onboarding{FirstName: "X", LastName: "Y", PersonalEmail: "x@y.org", Phone: "0102030405"}
	owner := "atl:members:*:member/" + jean.ID
	call(http.MethodGet, "/v1/members/me/export", nil, http.StatusForbidden)
	call(http.MethodPut, "/v1/members/me/onboarding", onboarding, http.StatusForbidden)
	call(http.MethodPost, "/internal/v1/attachments/authorize", map[string]string{"owner": owner, "action": "write"}, http.StatusForbidden)
	call(http.MethodPatch, path, map[string]string{"pronouns": "il"}, http.StatusForbidden)
	for _, sub := range []string{"", "?private=true", "/history", "/terms", "/mandates", "/trainings"} {
		call(http.MethodGet, path+sub, nil, http.StatusForbidden)
	}

	h.authz.grant("key", api.PermRead, api.PermUpdate)
	call(http.MethodGet, path, nil, http.StatusOK)
	call(http.MethodPatch, path, map[string]string{"pronouns": "il"}, http.StatusOK)
	call(http.MethodGet, path+"?private=true", nil, http.StatusForbidden)
	h.authz.grant("key", api.PermReadPrivate)
	if v := call(http.MethodGet, path+"?private=true", nil, http.StatusOK); v.Private == nil {
		t.Fatal("read_private scope")
	}
}
