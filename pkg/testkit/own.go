package testkit

import (
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/Atelier-Epita/intranet/pkg/principal"
)

// Own reads, one item at a time, a list that only answers the data of its caller, and returns its items.
// The user holds no permission. It fails the test unless the list refuses anonymous callers, API keys
// (those of the user included) and services, and ignores the user named in the query.
func (a *API) Own(path, user string) []json.RawMessage {
	a.t.Helper()
	refuse := func(caller string, status int) {
		a.t.Helper()
		if w := a.Call(http.MethodGet, path, caller, nil); w.Code != status {
			a.t.Errorf("%s as %q: %d, want %d: %s", path, caller, w.Code, status, w.Body)
		}
	}
	refuse("", http.StatusUnauthorized)
	refuse("ukey:"+user, http.StatusForbidden)
	refuse("key:"+user, http.StatusForbidden)
	build := a.User
	a.User = func(id string) principal.Principal { return principal.Principal{ID: id, Kind: principal.KindService} }
	refuse(user, http.StatusForbidden)
	a.User = build

	var out []json.RawMessage
	q := url.Values{"limit": {"1"}, "user_id": {"someone-else"}, "actor_id": {"someone-else"}}
	for range 100 {
		var page struct {
			Items      []json.RawMessage `json:"items"`
			NextCursor string            `json:"next_cursor"`
		}
		a.Expect(a.Call(http.MethodGet, path+"?"+q.Encode(), user, nil), http.StatusOK, &page)
		if page.Items == nil || len(page.Items) > 1 {
			a.t.Fatalf("%s: a page of %d items (null: %v)", path, len(page.Items), page.Items == nil)
		}
		out = append(out, page.Items...)
		if page.NextCursor == "" {
			return out
		}
		q.Set("cursor", page.NextCursor)
	}
	a.t.Fatalf("%s: the list does not end", path)
	return nil
}
