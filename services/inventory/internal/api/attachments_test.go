package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/issue"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
)

const authorizePath = "/internal/v1/attachments/authorize"

func (e *apiEnv) wantAuthorize(owner string, read, write int) {
	e.t.Helper()
	for _, a := range []struct {
		action string
		want   int
	}{{ActionRead, read}, {ActionWrite, write}} {
		action, want := a.action, a.want
		if r := e.do(http.MethodPost, authorizePath, AttachmentRequest{Owner: owner, Action: action}); r.Code != want {
			e.t.Fatalf("%s %s %s: %d, want %d: %s", e.user.ID, action, owner, r.Code, want, r.Body.String())
		}
	}
}

// TestAttachmentAuthorize covers the files delegate rules for issue photos.
func TestAttachmentAuthorize(t *testing.T) {
	e := newAPI(t)
	it := e.id("/v1/inventory/items", map[string]any{"kind": "tool", "name": "Scie", "site_id": "paris"})
	id := e.id("/v1/inventory/issues", map[string]any{"item_id": it, "title": "Lame cassée"})
	owner := issue.ARN("paris", id).String()
	ok, no := http.StatusNoContent, http.StatusForbidden
	reporterID := e.user.ID

	// The reporter reads and writes without any permission.
	e.authz.Set()
	e.wantAuthorize(owner, ok, ok)

	e.user.ID = "00000000-0000-4000-8000-000000000009"
	e.wantAuthorize(owner, no, no)
	// Item readers read; reporters write while the issue is open.
	e.authz.Set(PermRead, PermIssueReport)
	e.wantAuthorize(owner, ok, ok)
	if c := e.authz.Checks[len(e.authz.Checks)-3]; c.Perm != PermRead || c.Target != item.ARN("paris", it).String() {
		t.Fatalf("read check %+v", c)
	}
	e.user.ID = reporterID
	e.authz.Set(allPerms...)
	e.expect(http.StatusOK, http.MethodPut, "/v1/inventory/issues/"+id+"/status", map[string]any{"status": "in_progress"})
	e.user.ID = "00000000-0000-4000-8000-000000000009"
	e.authz.Set(PermRead, PermIssueReport)
	e.wantAuthorize(owner, ok, no)
	// Handlers write whatever the status.
	e.authz.Set(PermIssueHandle)
	e.wantAuthorize(owner, no, ok)
	// The reporter keeps access after the issue left the open status.
	e.user.ID = reporterID
	e.authz.Set()
	e.wantAuthorize(owner, ok, ok)

	// Authz failures are not denials.
	e.user.ID = "00000000-0000-4000-8000-000000000009"
	e.authz.Fail = errUnavailable
	e.wantAuthorize(owner, http.StatusServiceUnavailable, http.StatusServiceUnavailable)
}

func TestAttachmentAuthorizeRejects(t *testing.T) {
	e := newAPI(t)
	it := e.id("/v1/inventory/items", map[string]any{"kind": "tool", "name": "Scie", "site_id": "paris"})
	id := e.id("/v1/inventory/issues", map[string]any{"item_id": it, "title": "Lame cassée"})
	for _, owner := range []string{"atl:inventory:lyon:issue/" + id, "atl:borrowing:paris:issue/" + id,
		item.ARN("paris", it).String(), "atl:inventory:paris:issue/nope", "atl:inventory:paris:issue/01JZZZZZZZZZZZZZZZZZZZZZZZ", "x"} {
		e.expect(http.StatusNotFound, http.MethodPost, authorizePath, AttachmentRequest{Owner: owner, Action: ActionRead})
	}
	owner := issue.ARN("paris", id).String()
	e.expect(http.StatusUnprocessableEntity, http.MethodPost, authorizePath, AttachmentRequest{Owner: owner, Action: "delete"})
	e.expect(http.StatusBadRequest, http.MethodPost, authorizePath, "{")
	e.user = principal.Principal{}
	e.expect(http.StatusUnauthorized, http.MethodPost, authorizePath, AttachmentRequest{Owner: owner, Action: ActionRead})
}
