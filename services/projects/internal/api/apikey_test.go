package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/testenv"
)

// TestAPIKeyIsNotItsOwner: a user key needs scopes, even on the projects of its owner.
func TestAPIKeyIsNotItsOwner(t *testing.T) {
	x := newHarness(t)
	const key = "ukey:" + testenv.Owner
	x.authz.Grant(testenv.Owner, PermCreate, authzclient.Scope{All: true})
	p := x.create(testenv.Owner, "Robot")
	path := "/v1/projects/" + p.ID
	want := func(method, path string, body any, status int) {
		t.Helper()
		if w := x.Call(method, path, key, body); w.Code != status {
			t.Errorf("%s %s: %d %s", method, path, w.Code, w.Body)
		}
	}
	want(http.MethodGet, path, nil, http.StatusNotFound)
	want(http.MethodPatch, path, map[string]string{"name": "x"}, http.StatusNotFound)
	want(http.MethodDelete, path, nil, http.StatusNotFound)
	want(http.MethodGet, "/v1/projects?mine=true", nil, http.StatusForbidden)
	want(http.MethodPost, "/internal/v1/attachments/authorize", map[string]string{"owner": p.ARN().String(), "action": "write"}, http.StatusForbidden)
	var page pagination.Page[project.Project]
	x.Expect(x.Call(http.MethodGet, "/v1/projects", key, nil), http.StatusOK, &page)
	if len(page.Items) != 0 {
		t.Errorf("list: %d projects", len(page.Items))
	}

	x.authz.Grant(key, PermRead, authzclient.Scope{All: true})
	want(http.MethodPatch, path, map[string]string{"name": "x"}, http.StatusForbidden)
	x.Expect(x.Call(http.MethodGet, path, key, nil), http.StatusOK, &p)
	if p.Capabilities.Update || p.Capabilities.FilesRead {
		t.Errorf("capabilities %+v", p.Capabilities)
	}
}
