package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
)

// TestAttachmentAuthorize: the files of an event follow the project the event really has, whatever
// parents the caller names, and are only read by those who see its details.
func TestAttachmentAuthorize(t *testing.T) {
	const project, foreign, creator = "01J9ZQ3V5W6X7Y8Z9A0B1C2D3E", "01J9ZQ3V5W6X7Y8Z9A0B1C2D3F", "creator"
	x := newHarness(t)
	mine := authzclient.Scope{Projects: []string{project}}
	x.authz.Grant(creator, PermCreate, authzclient.Scope{All: true})
	x.authz.Grant("reader", PermRead, mine)
	x.authz.Grant("manager", PermRead, mine)
	x.authz.Grant("manager", PermUpdate, mine)
	create := func(projectID, visibility string, busy bool) string {
		return x.create(creator, event.Details{Title: "Bureau", SiteID: "paris", ProjectID: projectID, StartsAt: at(20, 10), EndsAt: at(20, 12),
			Visibility: visibility, ShowAsBusy: busy}).ARN().String()
	}
	public, private, busy := create(project, event.Public, false), create(project, event.Private, false), create(project, event.Private, true)
	outside, orphan := create(foreign, event.Public, false), create("", event.Public, false)
	const ok, no, unknown = http.StatusNoContent, http.StatusForbidden, http.StatusNotFound
	for _, tc := range []struct {
		name, user, owner string
		read, write       int
	}{
		{"public", "reader", public, ok, no},
		{"public", "manager", public, ok, ok},
		{"private", "reader", private, unknown, no},
		{"shown as busy", "reader", busy, unknown, no},
		{"private", "manager", private, ok, ok},
		{"other project", "manager", outside, no, no},
		{"no project", "manager", orphan, no, no},
		{"unknown", "manager", "atl:events:paris:event/" + ids.New(), unknown, unknown},
		{"other type", "manager", "atl:events:paris:calendar/" + ids.New(), unknown, unknown},
	} {
		for action, want := range map[string]int{"read": tc.read, "write": tc.write} {
			w := x.Call(http.MethodPost, "/internal/v1/attachments/authorize", tc.user, map[string]any{"owner": tc.owner, "action": action,
				"parents": []string{"atl:projects:paris:project/" + project}})
			if w.Code != want {
				t.Errorf("%s, %s, %s: %d %s, want %d", tc.name, tc.user, action, w.Code, w.Body, want)
			}
		}
	}
	// Every member reads events everywhere: only the invitees of a private event get its files.
	const invitee = "00000000-0000-4000-8000-0000000000c3"
	for _, u := range []string{"member", invitee} {
		x.authz.Grant(u, PermRead, authzclient.Scope{All: true})
	}
	closed := x.create(creator, event.Details{Title: "Bureau", SiteID: "paris", StartsAt: at(20, 10), EndsAt: at(20, 12),
		Visibility: event.Private, ShowAsBusy: true, Invitees: event.Invitees{UserIDs: []string{invitee}}}).ARN().String()
	for u, want := range map[string]int{"member": unknown, invitee: ok} {
		x.Expect(x.Call(http.MethodPost, "/internal/v1/attachments/authorize", u, map[string]any{"owner": closed, "action": "read"}), want, nil)
		x.Expect(x.Call(http.MethodPost, "/internal/v1/attachments/authorize", u, map[string]any{"owner": closed, "action": "write"}), no, nil)
	}
	x.authz.Fail = true
	x.Expect(x.Call(http.MethodPost, "/internal/v1/attachments/authorize", "reader", map[string]any{"owner": public, "action": "read"}),
		http.StatusServiceUnavailable, nil)
}
