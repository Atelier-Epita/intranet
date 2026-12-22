package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/testenv"
)

var all = authzclient.Scope{All: true}

// TestCreateIsCheckedOnTheSite: authz does not know the site of a project before its creation.
func TestCreateIsCheckedOnTheSite(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant(testenv.Owner, PermCreate, authzclient.Scope{Sites: []string{"paris"}})
	x.create(testenv.Owner, "Robe")
	if c := x.authz.Checks()[0]; c != PermCreate+" atl:projects:paris:project/*" {
		t.Fatalf("checked %s", c)
	}
	x.Expect(x.Call(http.MethodPost, "/v1/projects", testenv.Owner, map[string]any{"name": "Robe", "site_id": "lyon"}), http.StatusForbidden, nil)
}

func TestCreateAndGet(t *testing.T) {
	x := newHarness(t)
	x.Expect(x.Call(http.MethodPost, "/v1/projects", testenv.Owner, map[string]any{"name": "Robe", "site_id": "paris"}), http.StatusForbidden, nil)
	x.authz.Grant("*", PermCreate, all)
	x.Expect(x.Call(http.MethodPost, "/v1/projects", "", map[string]any{"name": "Robe", "site_id": "paris"}), http.StatusUnauthorized, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/projects", testenv.Owner, map[string]any{"site_id": "paris"}), http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/projects", "key:k", map[string]any{"name": "Robe", "site_id": "paris"}), http.StatusForbidden, nil)
	p := x.create(testenv.Owner, "Robe")
	if p.Capabilities == nil || !p.Capabilities.Update || !p.Capabilities.EditNeeds || p.Capabilities.ManageRoles || !p.Capabilities.FilesWrite {
		t.Fatalf("owner capabilities %+v", p.Capabilities)
	}
	var got project.Project
	x.Expect(x.Call(http.MethodGet, "/v1/projects/"+p.ID, testenv.Owner, nil), http.StatusOK, &got)
	if got.ID != p.ID || got.Roles.State != project.RolesReady {
		t.Fatalf("get %+v", got)
	}
	x.Expect(x.Call(http.MethodGet, "/v1/projects/"+p.ID, testenv.Stranger, nil), http.StatusNotFound, nil)
	// read_all only applies in admin mode.
	x.authz.Grant(testenv.Stranger, PermReadAll, all)
	x.Expect(x.Call(http.MethodGet, "/v1/projects/"+p.ID, testenv.Stranger, nil), http.StatusNotFound, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/projects/"+p.ID, testenv.Stranger+"!", nil), http.StatusOK, &got)
	if got.Capabilities.Update || got.Capabilities.FilesRead || got.Capabilities.EditNeeds {
		t.Fatalf("reader capabilities %+v", got.Capabilities)
	}
	x.authz.Grant(testenv.Member, PermRead, authzclient.Scope{Sites: []string{"paris"}})
	x.Expect(x.Call(http.MethodGet, "/v1/projects/"+p.ID, testenv.Member, nil), http.StatusOK, nil)
	x.authz.Fail = true
	x.Expect(x.Call(http.MethodGet, "/v1/projects/"+p.ID, testenv.Member, nil), http.StatusServiceUnavailable, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/projects/nope", testenv.Owner, nil), http.StatusNotFound, nil)
}

func TestUpdateStatusDelete(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant("*", PermCreate, all)
	p := x.create(testenv.Owner, "Robe")
	path := "/v1/projects/" + p.ID
	var got project.Project
	x.Expect(x.Call(http.MethodPatch, path, testenv.Owner, map[string]any{"name": "Robe rouge", "tags": []string{"Mode"}}), http.StatusOK, &got)
	if got.Name != "Robe rouge" || got.Tags[0] != "mode" {
		t.Fatalf("patched %+v", got)
	}
	x.Expect(x.Call(http.MethodPatch, path, testenv.Owner, map[string]any{"name": 3}), http.StatusBadRequest, nil)
	// A reader cannot edit; a non reader does not see the project.
	x.authz.Grant(testenv.Member, PermRead, all)
	x.Expect(x.Call(http.MethodPatch, path, testenv.Member, map[string]any{"name": "x"}), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodPatch, path, testenv.Stranger, map[string]any{"name": "x"}), http.StatusNotFound, nil)
	x.authz.Grant(testenv.Member, PermUpdate, authzclient.Scope{Projects: []string{p.ID}})
	x.Expect(x.Call(http.MethodPost, path+"/status", testenv.Member, map[string]any{"status": "in_progress"}), http.StatusOK, &got)
	if got.Status != project.StatusOngoing {
		t.Fatalf("status %s", got.Status)
	}
	x.Expect(x.Call(http.MethodPost, path+"/status", testenv.Member, map[string]any{"status": "draft"}), http.StatusConflict, nil)
	x.Expect(x.Call(http.MethodPost, path+"/status", testenv.Member, map[string]any{}), http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodPost, path+"/provision", testenv.Member, nil), http.StatusOK, nil)
	x.Expect(x.Call(http.MethodDelete, path, testenv.Member, nil), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodDelete, path, testenv.Owner, nil), http.StatusNoContent, nil)
	x.Expect(x.Call(http.MethodGet, path, testenv.Owner, nil), http.StatusNotFound, nil)
}

func TestList(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant("*", PermCreate, all)
	a := x.create(testenv.Owner, "Perceuse")
	b := x.create(testenv.Member, "Robe")
	c := x.create(testenv.Member, "Rideau")
	var page pagination.Page[project.Project]
	x.Expect(x.Call(http.MethodGet, "/v1/projects", testenv.Owner, nil), http.StatusOK, &page)
	if len(page.Items) != 1 || page.Items[0].ID != a.ID || page.Items[0].Capabilities != nil {
		t.Fatalf("own %+v", page)
	}
	x.Expect(x.Call(http.MethodGet, "/v1/projects?mine=true&limit=1", testenv.Member, nil), http.StatusOK, &page)
	if len(page.Items) != 1 || page.Items[0].ID != b.ID || page.NextCursor == "" {
		t.Fatalf("mine page 1 %+v", page)
	}
	x.Expect(x.Call(http.MethodGet, "/v1/projects?mine=true&limit=1&cursor="+page.NextCursor, testenv.Member, nil), http.StatusOK, &page)
	if len(page.Items) != 1 || page.Items[0].ID != c.ID {
		t.Fatalf("mine page 2 %+v", page)
	}
	x.authz.Grant(testenv.Stranger, PermReadAll, all)
	x.Expect(x.Call(http.MethodGet, "/v1/projects", testenv.Stranger, nil), http.StatusOK, &page)
	if len(page.Items) != 0 {
		t.Fatalf("read_all without admin mode %+v", page.Items)
	}
	x.Expect(x.Call(http.MethodGet, "/v1/projects?q=rid&status=draft&site=paris", testenv.Stranger+"!", nil), http.StatusOK, &page)
	if len(page.Items) != 1 || page.Items[0].ID != c.ID {
		t.Fatalf("admin search %+v", page.Items)
	}
	x.authz.Grant(testenv.Stranger, PermRead, authzclient.Scope{Sites: []string{"paris"}})
	x.Expect(x.Call(http.MethodGet, "/v1/projects?tag=x", testenv.Stranger+"!", nil), http.StatusOK, &page)
	x.Expect(x.Call(http.MethodGet, "/v1/projects?status=nope", testenv.Owner, nil), http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/projects?limit=0", testenv.Owner, nil), http.StatusBadRequest, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/projects?mine=true", "key:k", nil), http.StatusForbidden, nil)
	x.authz.Fail = true
	x.Expect(x.Call(http.MethodGet, "/v1/projects", testenv.Owner, nil), http.StatusServiceUnavailable, nil)
}

func TestAttachments(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant("*", PermCreate, all)
	p := x.create(testenv.Owner, "Robe")
	if err := x.env.Projects.AssignmentChanged(testenv.Service(), assignment(p.Roles.ParticipantID, testenv.Member)); err != nil {
		t.Fatal(err)
	}
	ask := func(user, owner, action string, status int) {
		t.Helper()
		x.Expect(x.Call(http.MethodPost, "/internal/v1/attachments/authorize", user, map[string]any{"owner": owner, "action": action}), status, nil)
	}
	owner := p.ARN().String()
	ask(testenv.Owner, owner, "write", http.StatusNoContent)
	ask(testenv.Member, owner, "read", http.StatusNoContent)
	ask(testenv.Member, owner, "write", http.StatusForbidden)
	ask(testenv.Stranger, owner, "read", http.StatusForbidden)
	ask(testenv.Owner, "atl:projects:lyon:project/"+p.ID, "read", http.StatusNotFound)
	ask(testenv.Owner, "atl:projects:paris:need/"+p.ID, "read", http.StatusNotFound)
	ask(testenv.Owner, "atl:inventory:paris:item/"+p.ID, "read", http.StatusNotFound)
	ask(testenv.Owner, "atl:projects:paris:project/01JM1SS1NG0000000000000000", "read", http.StatusNotFound)
	ask(testenv.Owner, owner, "delete", http.StatusUnprocessableEntity)
	ask("", owner, "read", http.StatusUnauthorized)
}

func assignment(role, user string) project.Assignment {
	return project.Assignment{ID: "A-" + user, RoleID: role, SubjectKind: "user", SubjectID: user, Active: true}
}
