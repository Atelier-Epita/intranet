package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
)

// TestAPIKeyIsNotItsOwner: a user key does not see, change or export the private events of its owner.
func TestAPIKeyIsNotItsOwner(t *testing.T) {
	x := newHarness(t)
	const owner = "00000000-0000-4000-8000-0000000000e1"
	const key = "ukey:" + owner
	x.authz.Grant(owner, PermCreate, authzclient.Scope{All: true})
	d := event.Details{Title: "Secret", SiteID: "paris", StartsAt: at(20, 10), EndsAt: at(20, 12), Visibility: event.Private}
	created := x.create(owner, d)
	d.Title, d.Invitees = "Invited", event.Invitees{UserIDs: []string{owner}}
	x.authz.Grant("u2", PermCreate, authzclient.Scope{All: true})
	invited := x.create("u2", d)
	want := func(method, path string, body any, status int) {
		t.Helper()
		if w := x.Call(method, path, key, body); w.Code != status {
			t.Errorf("%s %s: %d %s", method, path, w.Code, w.Body)
		}
	}
	want(http.MethodGet, "/v1/events/"+created.ID, nil, http.StatusNotFound)
	want(http.MethodGet, "/v1/events/"+invited.ID, nil, http.StatusNotFound)
	want(http.MethodDelete, "/v1/events/"+created.ID, nil, http.StatusNotFound)
	for _, path := range []string{"/v1/events", "/v1/events?mine=true"} {
		var p struct {
			Items []event.Event `json:"items"`
		}
		x.Expect(x.Call(http.MethodGet, path, key, nil), http.StatusOK, &p)
		if len(p.Items) != 0 {
			t.Errorf("%s: %d events", path, len(p.Items))
		}
	}
	// A calendar token acts as the user and outlives the key.
	for _, m := range []string{http.MethodPost, http.MethodGet, http.MethodDelete} {
		want(m, "/v1/events/me/calendar-token", nil, http.StatusForbidden)
	}
	x.authz.Grant(key, PermUpdate, authzclient.Scope{All: true})
	want(http.MethodGet, "/v1/events/"+created.ID, nil, http.StatusOK)
}
