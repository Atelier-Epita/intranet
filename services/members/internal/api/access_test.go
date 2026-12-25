package api_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/members/internal/api"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
	"github.com/Atelier-Epita/intranet/services/members/internal/training"
)

// siteScopes makes the fake authz honour the site parents, as authz does.
func (h *harness) siteScopes() {
	h.authz.Covers = func(s authzclient.Scope, target arn.ARN, parents []arn.ARN) bool {
		return testkit.Covers(s, target, parents) ||
			slices.ContainsFunc(parents, func(p arn.ARN) bool { return slices.Contains(s.Sites, p.Site) })
	}
}

// TestPhotoNeedsScopeForKeys: any signed-in user reads the photos, a key needs members.member.read.
func TestPhotoNeedsScopeForKeys(t *testing.T) {
	h := newHarness(t)
	h.grant(admin, api.PermCreate)
	jean := h.create(member.Input{FirstName: "Jean", LastName: "Dupont"})
	authorize := func(user string) int {
		return h.Call(http.MethodPost, "/internal/v1/attachments/authorize", user,
			map[string]string{"owner": member.ARN(jean.ID).String(), "action": "read"}).Code
	}
	for user, want := range map[string]int{"u2": http.StatusNoContent, "ukey:u2": http.StatusForbidden,
		"ukey:" + jean.ID: http.StatusForbidden, "key:p1": http.StatusForbidden} {
		if got := authorize(user); got != want {
			t.Errorf("%s: %d, want %d", user, got, want)
		}
	}
	h.grant("ukey:u2", api.PermRead)
	if got := authorize("ukey:u2"); got != http.StatusNoContent {
		t.Errorf("key with the scope: %d", got)
	}
}

func TestMoveNeedsPermissionOnTarget(t *testing.T) {
	h := newHarness(t)
	h.siteScopes()
	h.grant(admin, api.PermCreate, api.PermTraining)
	h.authz.Grant("paris", api.PermTraining, authzclient.Scope{Sites: []string{"paris"}})
	h.authz.Grant("paris", api.PermUpdate, authzclient.Scope{Sites: []string{"paris"}})

	var tt training.Type
	in := training.TypeInput{Name: "Laser", Site: "paris"}
	h.Expect(h.Call(http.MethodPost, "/v1/members/training-types", "paris", in), http.StatusCreated, &tt)
	path := "/v1/members/training-types/" + tt.ID
	in.Name = "Découpe laser"
	h.Expect(h.Call(http.MethodPut, path, "paris", in), http.StatusOK, nil)
	for _, site := range []string{"strasbourg", ""} {
		in.Site = site
		h.Expect(h.Call(http.MethodPut, path, "paris", in), http.StatusForbidden, nil)
	}
	h.Expect(h.Call(http.MethodPut, path, admin, in), http.StatusOK, nil)

	jean := h.create(member.Input{FirstName: "Jean", LastName: "Dupont", SiteIDs: []string{"paris"}})
	path = "/v1/members/" + jean.ID
	both := map[string]any{"site_ids": []string{"paris", "strasbourg"}}
	h.Expect(h.Call(http.MethodPatch, path, "paris", both), http.StatusForbidden, nil)
	h.Expect(h.Call(http.MethodPatch, path, "paris", map[string]any{"site_ids": []string{"paris"}}), http.StatusOK, nil)
	var out struct{ Results []struct{ Error string } }
	h.Expect(h.Call(http.MethodPost, "/v1/members/bulk", "paris", map[string]any{"ids": []string{jean.ID}, "action": "update",
		"site_ids": both["site_ids"]}), http.StatusOK, &out)
	if out.Results[0].Error != "forbidden" {
		t.Errorf("bulk: %+v", out)
	}
	h.authz.Grant("paris", api.PermUpdate, authzclient.Scope{Sites: []string{"paris", "strasbourg"}})
	h.Expect(h.Call(http.MethodPatch, path, "paris", both), http.StatusOK, nil)
}

// TestDepartedMembersAreHidden: reading one needs the permission that lists them.
func TestDepartedMembersAreHidden(t *testing.T) {
	h := newHarness(t)
	h.grant(admin, api.PermCreate, api.PermRead, api.PermDelete, api.PermForceDelete, api.PermTraining)
	h.grant("reader", api.PermRead)
	jean := h.create(member.Input{FirstName: "Jean", LastName: "Dupont"})
	var tt training.Type
	h.Expect(h.Call(http.MethodPost, "/v1/members/training-types", admin, training.TypeInput{Name: "Laser"}), http.StatusCreated, &tt)
	path := "/v1/members/" + jean.ID
	subs := []string{"", "?private=true", "/history", "/terms", "/mandates", "/trainings"}
	read := func(user string, want int) {
		t.Helper()
		for _, sub := range subs {
			if sub == "?private=true" && want == http.StatusOK && user != jean.ID {
				continue // needs read_private
			}
			if w := h.Call(http.MethodGet, path+sub, user, nil); w.Code != want {
				t.Errorf("%s reads %q: %d, want %d", user, sub, w.Code, want)
			}
		}
	}
	read("reader", http.StatusOK)
	h.Expect(h.Call(http.MethodDelete, path, admin, nil), http.StatusOK, nil)
	read("reader", http.StatusNotFound)
	read(admin, http.StatusOK)
	read(jean.ID, http.StatusOK)
	h.Expect(h.Call(http.MethodPost, path+"/trainings", "reader", map[string]string{"training_id": tt.ID}), http.StatusNotFound, nil)

	h.Expect(h.Call(http.MethodDelete, path+"?force=true", admin, nil), http.StatusOK, nil)
	read("reader", http.StatusOK) // pseudonym only
}
