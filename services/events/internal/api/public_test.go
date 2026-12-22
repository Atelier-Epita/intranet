package api

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
	"github.com/Atelier-Epita/intranet/services/events/internal/token"
)

// seed creates a weekly public event and a private one on site paris (both by u1); the private
// event invites read_private holders.
func (x *harness) seed() (event.Event, event.Event) {
	yes := true
	x.authz.Grant("u1", PermCreate, authzclient.Scope{Sites: []string{"paris"}})
	pub := x.create("u1", event.Details{Title: "Soirée makers", StartsAt: at(6, 18), EndsAt: at(6, 20),
		SiteID: "paris", Location: "Atelier", Visibility: event.Public, ExternalGuestsAllowed: true,
		Recurrence: &event.Recurrence{RRule: "FREQ=WEEKLY"}})
	priv := x.create("u1", event.Details{Title: "Réunion bureau", StartsAt: at(7, 19), EndsAt: at(7, 21),
		SiteID: "paris", InviteReadPrivateHolders: &yes})
	return pub, priv
}

func TestPublicEvents(t *testing.T) {
	x := newHarness(t)
	pub, _ := x.seed()
	w := x.Call(http.MethodGet, "/v1/public/events?"+q(at(6, 0), at(21, 0))+"&limit=1", "", nil)
	if w.Header().Get("Cache-Control") != publicCache {
		t.Fatalf("cache %q", w.Header().Get("Cache-Control"))
	}
	var page struct {
		Items      []map[string]any `json:"items"`
		NextCursor string           `json:"next_cursor"`
	}
	x.Expect(w, http.StatusOK, &page)
	if len(page.Items) != 1 || page.NextCursor == "" {
		t.Fatalf("page %+v", page)
	}
	keys := make([]string, 0)
	for k := range page.Items[0] {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	want := "all_day,busy,description,ends_at,external_guests_allowed,id,location,site_id,starts_at,title"
	if strings.Join(keys, ",") != want {
		t.Fatalf("public event keys %v", keys)
	}
	it := page.Items[0]
	if it["title"] != "Soirée makers" || it["starts_at"] != "2026-10-06T18:00:00+02:00" ||
		!strings.HasPrefix(it["id"].(string), pub.ID+":") || it["external_guests_allowed"] != true {
		t.Fatalf("item %+v", it)
	}
	// Following pages: three occurrences in total, the private event never shows.
	var next struct {
		Items []PublicEvent `json:"items"`
	}
	x.Expect(x.Call(http.MethodGet, "/v1/public/events?"+q(at(6, 0), at(21, 0))+"&cursor="+page.NextCursor, "", nil),
		http.StatusOK, &next)
	if len(next.Items) != 2 || next.Items[1].StartsAt.Day() != 20 {
		t.Fatalf("next %+v", next.Items)
	}
	// Defaults: from now (06 at 10:00 UTC), for five days.
	var def struct{ Items []PublicEvent }
	x.Expect(x.Call(http.MethodGet, "/v1/public/events", "", nil), http.StatusOK, &def)
	if len(def.Items) != 1 {
		t.Fatalf("default window %+v", def.Items)
	}
	for _, bad := range []string{"from=yesterday", "to=x", q(at(6, 0), at(5, 0)), q(at(1, 0), at(1, 0).AddDate(0, 3, 0)),
		"limit=-1", "cursor=%25%25"} {
		if w := x.Call(http.MethodGet, "/v1/public/events?"+bad, "", nil); w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d", bad, w.Code)
		}
	}
}

func TestPublicCalendar(t *testing.T) {
	x := newHarness(t)
	x.seed()
	w := x.Call(http.MethodGet, "/v1/public/calendar.ics", "", nil)
	x.Expect(w, http.StatusOK, nil)
	body := w.Body.String()
	if w.Header().Get("Content-Type") != icsType || w.Header().Get("Cache-Control") != publicCache ||
		!strings.Contains(body, "SUMMARY:Soirée makers") || strings.Contains(body, "Réunion") ||
		!strings.Contains(body, "RRULE:FREQ=WEEKLY") || !strings.Contains(body, "@api.test") {
		t.Fatalf("feed %s", body)
	}
}

func TestCalendarToken(t *testing.T) {
	x := newHarness(t)
	x.seed()
	x.Expect(x.Call(http.MethodGet, "/v1/events/me/calendar-token", "u2", nil), http.StatusNotFound, nil)
	var issued token.Issued
	w := x.Call(http.MethodPost, "/v1/events/me/calendar-token", "u2", nil)
	x.Expect(w, http.StatusCreated, &issued)
	if w.Header().Get("Cache-Control") != privateCache || !strings.HasSuffix(issued.URL, issued.Token+".ics") {
		t.Fatalf("issued %+v", issued)
	}
	var meta map[string]any
	x.Expect(x.Call(http.MethodGet, "/v1/events/me/calendar-token", "u2", nil), http.StatusOK, &meta)
	if _, leaked := meta["token"]; leaked || meta["created_at"] == nil {
		t.Fatalf("metadata %v", meta)
	}

	feed := "/v1/public/calendar/" + issued.Token + ".ics"
	w = x.Call(http.MethodGet, feed, "", nil)
	x.Expect(w, http.StatusOK, nil)
	if strings.Contains(w.Body.String(), "Réunion") || w.Header().Get("Cache-Control") != privateCache ||
		w.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Fatal("private event leaked without read_private")
	}
	// The feed is evaluated with the owner's read_private scope.
	x.authz.Grant("u2", PermReadPrivate, authzclient.Scope{Sites: []string{"paris"}})
	w = x.Call(http.MethodGet, feed, "", nil)
	if body := w.Body.String(); !strings.Contains(body, "Réunion bureau") || !strings.Contains(body, "CLASS:PRIVATE") {
		t.Fatalf("token feed %s", body)
	}

	for _, bad := range []string{"/v1/public/calendar/" + issued.Token, "/v1/public/calendar/" + strings.Repeat("a", 43) + ".ics"} {
		if w := x.Call(http.MethodGet, bad, "", nil); w.Code != http.StatusNotFound || testkit.Code(w) != "calendar_token_not_found" {
			t.Errorf("%s: %d", bad, w.Code)
		}
	}
	x.authz.Fail = true
	x.Expect(x.Call(http.MethodGet, feed, "", nil), http.StatusServiceUnavailable, nil)
	x.authz.Fail = false
	x.h.Signer = failSigner{}
	x.Expect(x.Call(http.MethodGet, feed, "", nil), http.StatusInternalServerError, nil)

	x.Expect(x.Call(http.MethodDelete, "/v1/events/me/calendar-token", "u2", nil), http.StatusNoContent, nil)
	x.Expect(x.Call(http.MethodGet, feed, "", nil), http.StatusNotFound, nil)
	x.Expect(x.Call(http.MethodDelete, "/v1/events/me/calendar-token", "u2", nil), http.StatusNotFound, nil)

	// Tokens belong to users: anonymous callers and project API keys are rejected.
	x.Expect(x.Call(http.MethodPost, "/v1/events/me/calendar-token", "", nil), http.StatusUnauthorized, nil)
	for _, m := range []string{http.MethodGet, http.MethodPost, http.MethodDelete} {
		x.Expect(x.Call(m, "/v1/events/me/calendar-token", "key:K1", nil), http.StatusForbidden, nil)
	}
}

func TestResync(t *testing.T) {
	x := newHarness(t)
	x.Expect(x.Call(http.MethodPost, "/v1/events/calendar/resync", "u1", nil), http.StatusForbidden, nil)
	x.authz.Grant("u1", PermCalendar, authzclient.Scope{All: true})
	var out map[string]int
	x.Expect(x.Call(http.MethodPost, "/v1/events/calendar/resync", "u1", nil), http.StatusOK, &out)
	if out["checked"] != 3 {
		t.Fatalf("resync %v", out)
	}
	x.sync.err = errors.New("google down")
	x.Expect(x.Call(http.MethodPost, "/v1/events/calendar/resync", "u1", nil), http.StatusBadGateway, nil)
}

func TestStoreDown(t *testing.T) {
	x := newHarness(t)
	_ = x.env.Store.Client.Disconnect(t.Context())
	for _, path := range []string{"/v1/public/events", "/v1/public/calendar.ics",
		"/v1/public/calendar/" + strings.Repeat("a", 43) + ".ics"} {
		if w := x.Call(http.MethodGet, path, "", nil); w.Code != http.StatusServiceUnavailable {
			t.Errorf("%s: %d", path, w.Code)
		}
	}
	for _, path := range []string{"/v1/events", "/v1/events/occurrences", "/v1/events/me/calendar-token", "/v1/events/X"} {
		if w := x.Call(http.MethodGet, path, "u1", nil); w.Code != http.StatusServiceUnavailable {
			t.Errorf("%s: %d %s", path, w.Code, w.Body)
		}
	}
}
