package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/issue"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

const authorizePath = "/internal/v1/attachments/authorize"

func attach(owner, action string) map[string]any {
	return map[string]any{"owner": owner, "action": action}
}

func issueARN(id string) string { return issue.Issue{ID: id, SiteID: "paris"}.ARN().String() }

func (e *apiEnv) wantAuthorize(owner string, read, write int) {
	e.t.Helper()
	e.expect(read, http.MethodPost, authorizePath, attach(owner, "read"))
	e.expect(write, http.MethodPost, authorizePath, attach(owner, "write"))
}

// TestAttachmentAuthorize covers the files delegate rules for issue photos.
func TestAttachmentAuthorize(t *testing.T) {
	e := newAPI(t)
	it := e.id(itemsURL, map[string]any{"kind": "tool", "name": "Scie", "site_id": "paris"})
	id := e.id("/v1/inventory/issues", map[string]any{"item_id": it, "title": "Lame cassée"})
	owner := issueARN(id)
	ok, no := http.StatusNoContent, http.StatusForbidden

	// The reporter reads and writes without any permission.
	e.grant()
	e.wantAuthorize(owner, ok, ok)

	e.user = other
	e.wantAuthorize(owner, no, no)
	// Readers of the item read; reporters write while the issue is open.
	e.authz.Grant("*", PermRead, authzclient.Scope{IDs: []string{it}})
	e.authz.Grant("*", PermIssueReport, authzclient.Scope{All: true})
	e.wantAuthorize(owner, ok, ok)
	if _, err := e.Issues.SetStatus(testenv.Ctx(), id, issue.StatusInProgress, ""); err != nil {
		t.Fatal(err)
	}
	e.wantAuthorize(owner, ok, no)
	// Handlers write whatever the status.
	e.grant(PermIssueHandle)
	e.wantAuthorize(owner, no, ok)
	// The reporter keeps access after the issue left the open status.
	e.user = testenv.User
	e.grant()
	e.wantAuthorize(owner, ok, ok)

	// Authz failures are not denials.
	e.user = other
	e.authz.Fail = true
	e.wantAuthorize(owner, http.StatusServiceUnavailable, http.StatusServiceUnavailable)
}

func TestAttachmentAuthorizeRejects(t *testing.T) {
	e := newAPI(t)
	it := e.id(itemsURL, map[string]any{"kind": "tool", "name": "Scie", "site_id": "paris"})
	id := e.id("/v1/inventory/issues", map[string]any{"item_id": it, "title": "Lame cassée"})
	for _, owner := range []string{"atl:inventory:lyon:issue/" + id, "atl:borrowing:paris:issue/" + id,
		item.ARN("lyon", it).String(), "atl:inventory:paris:location/" + it, "atl:inventory:paris:issue/nope", "atl:inventory:paris:issue/01JZZZZZZZZZZZZZZZZZZZZZZZ"} {
		e.expect(http.StatusNotFound, http.MethodPost, authorizePath, attach(owner, "read"))
	}
	e.user = ""
	e.expect(http.StatusUnauthorized, http.MethodPost, authorizePath, attach(issueARN(id), "read"))
}

// TestAttachmentAuthorizeItem: the photos of an item follow the project the item really has, whatever
// parents the caller names.
func TestAttachmentAuthorizeItem(t *testing.T) {
	const project, foreign = "01J9ZQ3V5W6X7Y8Z9A0B1C2D3E", "01J9ZQ3V5W6X7Y8Z9A0B1C2D3F"
	e := newAPI(t)
	create := func(projectID string) string {
		return item.ARN("paris", e.id(itemsURL, map[string]any{"kind": "tool", "name": "Scie", "site_id": "paris", "project_id": projectID})).String()
	}
	inside, outside, orphan := create(project), create(foreign), create("")
	e.grant()
	e.user = other
	e.authz.Grant(other, PermRead, onProject(project))
	e.authz.Grant(other, PermUpdate, onProject(project))
	for owner, want := range map[string]int{
		inside: http.StatusNoContent, outside: http.StatusForbidden, orphan: http.StatusForbidden,
		item.ARN("paris", "01JZZZZZZZZZZZZZZZZZZZZZZZ").String(): http.StatusNotFound,
	} {
		for _, action := range []string{"read", "write"} {
			body := attach(owner, action)
			body["parents"] = []string{"atl:projects:paris:project/" + project}
			e.expect(want, http.MethodPost, authorizePath, body)
		}
	}
}
