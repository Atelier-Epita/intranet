package api_test

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/members/internal/api"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
	"github.com/Atelier-Epita/intranet/services/members/internal/provision"
)

type created struct {
	Member       *member.View             `json:"member"`
	Password     string                   `json:"workspace_initial_password"`
	Provisioning *member.ProvisioningView `json:"provisioning"`
}

func (h *harness) create(in member.Input) member.View {
	h.t.Helper()
	var res created
	h.expect(h.req(http.MethodPost, "/v1/members", admin, in), http.StatusCreated, &res)
	return *res.Member
}

func TestMembersAPI(t *testing.T) {
	h := newHarness(t)
	h.authz.grant(admin, api.PermCreate, api.PermRead, api.PermUpdate, api.PermDelete, api.PermReadPrivate, api.PermForceDelete)
	h.env.Directory.Add(provision.User{ID: admin, Email: "admin@test.example", FirstName: "Admin", LastName: "Dev"})

	h.expect(h.req(http.MethodGet, "/v1/members/me", "", nil), http.StatusUnauthorized, nil)
	h.expect(h.req(http.MethodGet, "/v1/members/me", "svc", nil, "X-Test-Kind", string(principal.KindService)), http.StatusForbidden, nil)
	var me member.View
	h.expect(h.req(http.MethodGet, "/v1/members/me", admin, nil), http.StatusOK, &me)
	if me.ID != admin || me.Private == nil || me.DisplayName != "Admin Dev" {
		t.Fatalf("me: %+v", me)
	}

	var res created
	h.expect(h.req(http.MethodPost, "/v1/members", admin, member.Input{FirstName: "Jean", LastName: "Dupont",
		PersonalEmail: "jean@perso.fr", SiteIDs: []string{"paris"}}), http.StatusCreated, &res)
	jean := *res.Member
	if res.Password == "" || jean.WorkspaceEmail != "jean.dupont@test.example" {
		t.Fatalf("create: %+v", res)
	}
	h.expect(h.req(http.MethodPost, "/v1/members", "u2", member.Input{FirstName: "a", LastName: "b"}), http.StatusForbidden, nil)
	h.expect(h.req(http.MethodPost, "/v1/members", admin, []byte("{")), http.StatusBadRequest, nil)
	h.expect(h.req(http.MethodPost, "/v1/members", admin, member.Input{FirstName: "a"}), http.StatusUnprocessableEntity, nil)

	// Provisioning failure then retry.
	h.env.Directory.FailCreate = errNow
	h.expect(h.req(http.MethodPost, "/v1/members", admin, member.Input{FirstName: "Kim", LastName: "Lee"}), http.StatusAccepted, &res)
	var provs page[member.ProvisioningView]
	h.expect(h.req(http.MethodGet, "/v1/members/provisionings", admin, nil), http.StatusOK, &provs)
	if len(provs.Items) != 1 || provs.Items[0].Error != "keycloak_failed" {
		t.Fatalf("provisionings: %+v", provs)
	}
	h.expect(h.req(http.MethodPost, "/v1/members/provisionings/"+res.Provisioning.ID+"/retry", admin, nil), http.StatusAccepted, nil)
	h.env.Directory.FailCreate = nil
	h.expect(h.req(http.MethodPost, "/v1/members/provisionings/"+res.Provisioning.ID+"/retry", admin, nil), http.StatusCreated, &res)
	h.expect(h.req(http.MethodPost, "/v1/members/provisionings/x/retry", "u2", nil), http.StatusForbidden, nil)
	h.expect(h.req(http.MethodGet, "/v1/members/provisionings?limit=0", admin, nil), http.StatusBadRequest, nil)

	// Reads: others need members.member.read, private data needs read_private.
	var v member.View
	h.expect(h.req(http.MethodGet, "/v1/members/"+jean.ID, "u2", nil), http.StatusForbidden, nil)
	h.expect(h.req(http.MethodGet, "/v1/members/"+jean.ID, admin, nil), http.StatusOK, &v)
	if v.Private != nil {
		t.Fatal("private data without asking")
	}
	h.expect(h.req(http.MethodGet, "/v1/members/"+jean.ID+"?private=true", admin, nil), http.StatusOK, &v)
	if v.Private == nil || v.Private.PersonalEmail != "jean@perso.fr" {
		t.Fatalf("private: %+v", v)
	}
	h.authz.grant("u3", api.PermRead)
	h.expect(h.req(http.MethodGet, "/v1/members/"+jean.ID+"?private=true", "u3", nil), http.StatusForbidden, nil)
	h.expect(h.req(http.MethodGet, "/v1/members/"+jean.ID, jean.ID, nil), http.StatusOK, &v)
	if v.Private == nil {
		t.Fatal("self must see private data")
	}
	h.expect(h.req(http.MethodGet, "/v1/members/nope", admin, nil), http.StatusNotFound, nil)

	// Updates: self for basic fields, members.member.update otherwise.
	h.expect(h.req(http.MethodPatch, "/v1/members/"+jean.ID, jean.ID, map[string]any{"display_name": "JD"}), http.StatusOK, &v)
	if v.DisplayName != "JD" {
		t.Fatal("self update")
	}
	h.expect(h.req(http.MethodPatch, "/v1/members/"+jean.ID, jean.ID, map[string]any{"poles": []string{"tech"}}), http.StatusForbidden, nil)
	h.expect(h.req(http.MethodPatch, "/v1/members/"+jean.ID, admin, map[string]any{"poles": []string{"tech"}}), http.StatusOK, nil)
	h.expect(h.req(http.MethodPatch, "/v1/members/"+jean.ID, admin, []byte("[")), http.StatusBadRequest, nil)
	h.expect(h.req(http.MethodPut, "/v1/members/"+jean.ID+"/status", admin, map[string]string{"status": "bureau"}), http.StatusOK, &v)
	if v.Status != "bureau" {
		t.Fatal("status")
	}
	h.expect(h.req(http.MethodPut, "/v1/members/"+jean.ID+"/status", admin, map[string]string{}), http.StatusUnprocessableEntity, nil)

	// Lists.
	var list page[member.View]
	h.expect(h.req(http.MethodGet, "/v1/members?limit=1", admin, nil), http.StatusOK, &list)
	if len(list.Items) != 1 || list.NextCursor == "" {
		t.Fatalf("list: %+v", list)
	}
	h.expect(h.req(http.MethodGet, "/v1/members?q=dupont", admin, nil), http.StatusOK, &list)
	if len(list.Items) != 1 {
		t.Fatalf("search: %+v", list)
	}
	h.expect(h.req(http.MethodGet, "/v1/members", "u2", nil), http.StatusForbidden, nil)
	h.expect(h.req(http.MethodGet, "/v1/members?include_deleted=true", "u3", nil), http.StatusForbidden, nil)
	h.expect(h.req(http.MethodGet, "/v1/members?include_deleted=true", admin, nil), http.StatusOK, nil)
	h.expect(h.req(http.MethodGet, "/v1/members?cursor=!!!", admin, nil), http.StatusBadRequest, nil)

	// Sub-resources and history.
	var terms page[map[string]any]
	h.expect(h.req(http.MethodGet, "/v1/members/"+jean.ID+"/terms", jean.ID, nil), http.StatusOK, &terms)
	if len(terms.Items) != 1 {
		t.Fatal("terms")
	}
	h.expect(h.req(http.MethodGet, "/v1/members/"+jean.ID+"/terms", "u2", nil), http.StatusForbidden, nil)
	var hist page[map[string]any]
	h.expect(h.req(http.MethodGet, "/v1/members/"+jean.ID+"/history?limit=2", admin, nil), http.StatusOK, &hist)
	if len(hist.Items) != 2 || hist.NextCursor == "" {
		t.Fatalf("history: %+v", hist)
	}
	h.expect(h.req(http.MethodGet, "/v1/members/"+jean.ID+"/history?cursor="+hist.NextCursor, admin, nil), http.StatusOK, nil)

	// Sync from Keycloak.
	other := provision.NewUUID()
	h.env.Directory.Add(provision.User{ID: other, FirstName: "Syn", LastName: "Ced"})
	h.expect(h.req(http.MethodPost, "/v1/members/sync/"+other, "u2", nil), http.StatusForbidden, nil)
	h.expect(h.req(http.MethodPost, "/v1/members/sync/"+other, admin, nil), http.StatusOK, nil)

	// Departure, restore, force delete.
	h.expect(h.req(http.MethodDelete, "/v1/members/"+jean.ID, "u3", nil), http.StatusForbidden, nil)
	h.expect(h.req(http.MethodDelete, "/v1/members/"+jean.ID, admin, nil), http.StatusOK, &v)
	if v.PurgeAt == nil {
		t.Fatal("purge_at")
	}
	h.expect(h.req(http.MethodPost, "/v1/members/"+jean.ID+"/restore", admin, nil), http.StatusOK, nil)
	h.expect(h.req(http.MethodDelete, "/v1/members/"+jean.ID+"?force=true", admin, nil), http.StatusOK, &v)
	if !v.Erased {
		t.Fatal("erased")
	}
	h.expect(h.req(http.MethodDelete, "/v1/members/"+jean.ID+"?force=true", admin, nil), http.StatusConflict, nil)
}
