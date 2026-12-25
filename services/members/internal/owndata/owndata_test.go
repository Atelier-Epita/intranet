package owndata

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
)

const me = "u1"

// fake answers every service; answers maps a path (with its query, without limit and cursor) to a handler.
func fake(t *testing.T, answers map[string]http.HandlerFunc) (*Reader, func() []string) {
	t.Helper()
	var mu sync.Mutex
	var unknown []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(principal.Header) != "token-of-u1" {
			t.Errorf("%s: called without the token of the caller", r.URL)
		}
		q := r.URL.Query()
		q.Del("limit")
		q.Del("cursor")
		key := r.URL.Path
		if len(q) > 0 {
			key += "?" + q.Encode()
		}
		if h, ok := answers[key]; ok {
			h(w, r)
			return
		}
		mu.Lock()
		unknown = append(unknown, key)
		mu.Unlock()
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	u := srv.URL
	return New(URLs{Audit: u, Authz: u, Borrowing: u, Devices: u, Discord: u, Events: u, Files: u, Finance: u, Inventory: u,
		Notifications: u, Projects: u, Sales: u},
		slog.New(slog.DiscardHandler)), func() []string { return unknown }
}

func answer(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(body)) }
}

func read(t *testing.T, r *Reader) (map[string]Section, string) {
	t.Helper()
	p := principal.Principal{ID: me, Kind: principal.KindUser}
	ctx := principal.WithToken(principal.WithContext(t.Context(), p), "token-of-u1")
	out := r.Read(ctx, me)
	b, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	return out, string(b)
}

// TestReadsEveryPage: nothing is cut, and a failure is told instead of being hidden.
func TestReadsEveryPage(t *testing.T) {
	const pages = 60 // 12 000 items
	logins := func(failAt int) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			n := 0
			_, _ = fmt.Sscan(r.URL.Query().Get("cursor"), &n)
			if n == failAt {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			next := ""
			if n+1 < pages {
				next = fmt.Sprint(n + 1)
			}
			items := strings.TrimSuffix(strings.Repeat(`{"ip":"192.0.2.1"},`, 200), ",")
			_, _ = fmt.Fprintf(w, `{"items":[%s],"next_cursor":%q}`, items, next)
		}
	}
	for name, tc := range map[string]struct {
		h      http.HandlerFunc
		status Status
		items  int
	}{
		"all":       {logins(-1), Complete, pages * 200},
		"cut":       {logins(3), Partial, 3 * 200},
		"down":      {logins(0), Unavailable, 0},
		"same page": {answer(`{"items":[{}],"next_cursor":"x"}`), Partial, 2},
		"none":      {answer(`{"items":[],"next_cursor":""}`), Complete, 0},
	} {
		r, _ := fake(t, map[string]http.HandlerFunc{"/v1/authz/me/logins": tc.h})
		out, _ := read(t, r)
		if s := out["logins"]; s.Status != tc.status || len(s.Items) != tc.items || s.Items == nil {
			t.Errorf("%s: %s with %d items", name, s.Status, len(s.Items))
		}
		if s, ok := out["projects"]; !ok || s.Status != Unavailable {
			t.Errorf("%s: a failing service must stay listed: %+v", name, s)
		}
	}
}

// TestOnlyOwnData: other people named by the services do not leave with the export.
func TestOnlyOwnData(t *testing.T) {
	page := func(item string) http.HandlerFunc { return answer(`{"items":[` + item + `],"next_cursor":""}`) }
	r, unknown := fake(t, map[string]http.HandlerFunc{
		"/v1/authz/me/logins":      page(`{"ip":"192.0.2.1"}`),
		"/v1/authz/me/assignments": page(`{"role_id":"r1","created_by":"OTHER"}`),
		"/v1/authz/me/api-keys":    page(`{"id":"k1"}`),
		"/v1/authz/me/mfa":         page(`{"kind":"totp"}`),
		"/v1/borrowing/sheets?borrower_kind=member&member_id=u1&mine=true": page(
			`{"id":"s1","borrower":{"display_name":"Me"},"approved_by":"OTHER","returns":[{"by":"OTHER","item_ids":["i1"]}]}`),
		"/v1/borrowing/sheets?mine=true": page(`{"id":"s2","created_by":"u1","borrower":{"display_name":"OTHER"}},` +
			`{"id":"HIDDEN","created_by":"OTHER"}`),
		"/v1/events?mine=true":                              page(`{"id":"e1","title":"Mine","invitees":[{"id":"OTHER"}]}`),
		"/v1/events/me/calendar-token":                      func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) },
		"/v1/finance/expenses?mine=true":                    page(`{"id":"x1","amount_cents":1200,"decided_by":"OTHER"}`),
		"/v1/finance/purchases?mine=true":                   page(`{"id":"p1","approved_by":"OTHER","received_by":"OTHER"}`),
		"/v1/projects?mine=true":                            page(`{"id":"pr1","owner_id":"OTHER","members":[{"id":"OTHER"}]}`),
		"/v1/files?owner=atl%3Amembers%3A%2A%3Amember%2Fu1": page(`{"id":"f1","uploaded_by":"OTHER"}`),
		"/v1/events/me/invitations":                         page(`{"id":"e2","title":"Invited","created_by":"OTHER","invitees":{"user_ids":["OTHER"]}}`),
		"/v1/finance/me/customers":                          page(`{"id":"c1","name":"Me","has_notes":true,"notes":"HIDDEN","created_by":"OTHER"}`),
		"/v1/projects/me/tasks":                             page(`{"id":"t1","name":"Cut","assignee_id":"u1","text":"HIDDEN"}`),
		"/v1/sales/me/orders":                               page(`{"id":"o1","number":"C-1","customer_id":"OTHER","subject":"HIDDEN"}`),
		"/v1/inventory/me/activity":                         page(`{"id":"a1","kind":"stock","data":{"unit_cost":"HIDDEN"}}`),
		"/v1/inventory/me/issues":                           page(`{"id":"i1","title":"Broken","assignee_id":"OTHER","resolution":"HIDDEN"}`),
		"/v1/devices/me/prints":                             page(`{"id":"d1","filename":"a.gcode","attributed_by":"OTHER"}`),
		"/v1/files/me/uploads":                              page(`{"id":"f2","owner_type":"inventory.item","owner":"HIDDEN"}`),
		"/v1/audit/me/records":                              page(`{"id":"r1","action":"a","refs":{"member":"OTHER"}}`),
		"/v1/notifications":                                 page(`{"type":"t","title":"Hello"}`),
		"/v1/notifications/preferences":                     answer(`{"types":[{"type":"t","channels":["email"]}]}`),
		"/v1/notifications/webhooks":                        page(`{"id":"w1","url_hint":"…abcd"}`),
		"/v1/discord/me/link":                               answer(`{"linked":true,"username":"me"}`),
	})
	out, body := read(t, r)
	for _, s := range []string{"OTHER", "HIDDEN"} {
		if strings.Contains(body, s) {
			t.Errorf("the export names someone else: %s", body)
		}
	}
	if us := unknown(); len(us) != 0 {
		t.Errorf("unexpected calls: %v", us)
	}
	if len(NotIncluded) != 0 || NotIncluded == nil {
		t.Errorf("not included: %#v", NotIncluded)
	}
	for name, s := range out {
		want := 1
		if name == "calendar_link" {
			want = 0
		}
		if s.Status != Complete || len(s.Items) != want {
			t.Errorf("%s: %+v", name, s)
		}
	}
}
