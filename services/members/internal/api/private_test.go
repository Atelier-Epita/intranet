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
