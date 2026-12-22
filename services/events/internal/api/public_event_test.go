package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
)

func TestPublicEventDetail(t *testing.T) {
	x := newHarness(t)
	pub, _ := x.seed()
	w := x.Call(http.MethodGet, "/v1/public/events/"+pub.ID, "", nil)
	if w.Header().Get("Cache-Control") != publicCache {
		t.Fatalf("cache %q", w.Header().Get("Cache-Control"))
	}
	var raw map[string]json.RawMessage
	x.Expect(w, http.StatusOK, &raw)
	keys := make([]string, 0, len(raw))
	for k := range raw {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	want := "all_day,description,external_guests_allowed,id,location,next,recurring,site_id,title"
	if strings.Join(keys, ",") != want {
		t.Fatalf("keys %v", keys)
	}
	var d PublicEventDetail
	x.Expect(w, http.StatusOK, &d)
	if d.ID != pub.ID || d.Title != "Soirée makers" || !d.Recurring || !d.ExternalGuestsAllowed || d.Next == nil ||
		d.Next.StartsAt.Format(time.RFC3339) != "2026-10-06T18:00:00+02:00" || !d.Next.EndsAt.Equal(at(6, 20)) {
		t.Fatalf("detail %+v %+v", d, d.Next)
	}
	// An occurrence in progress is still the next one; once it ends, the following one is.
	x.env.Clock.Set(at(6, 19))
	if d := x.detail(pub.ID); d.Next == nil || !d.Next.StartsAt.Equal(at(6, 18)) {
		t.Fatalf("in progress %+v", d.Next)
	}
	x.env.Clock.Set(at(6, 20))
	if d := x.detail(pub.ID); d.Next == nil || !d.Next.StartsAt.Equal(at(13, 18)) {
		t.Fatalf("after %+v", d.Next)
	}
}

func (x *harness) detail(id string) PublicEventDetail {
	var d PublicEventDetail
	x.Expect(x.Call(http.MethodGet, "/v1/public/events/"+id, "", nil), http.StatusOK, &d)
	return d
}

func TestPublicEventDetailOver(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant("u1", PermCreate, authzclient.Scope{Sites: []string{"paris"}})
	single := x.create("u1", event.Details{Title: "Portes ouvertes", StartsAt: at(1, 10), EndsAt: at(1, 12),
		SiteID: "paris", Visibility: event.Public})
	series := x.create("u1", event.Details{Title: "Atelier", StartsAt: at(1, 18), EndsAt: at(1, 20),
		SiteID: "paris", Visibility: event.Public, Recurrence: &event.Recurrence{RRule: "FREQ=DAILY;COUNT=3"}})
	for _, e := range []event.Event{single, series} {
		var raw map[string]any
		x.Expect(x.Call(http.MethodGet, "/v1/public/events/"+e.ID, "", nil), http.StatusOK, &raw)
		if v, ok := raw["next"]; !ok || v != nil {
			t.Fatalf("%s next %v", e.Title, raw)
		}
	}
	if x.detail(single.ID).Recurring || !x.detail(series.ID).Recurring {
		t.Fatal("recurring flag")
	}
	x.env.Clock.Set(at(2, 19))
	if d := x.detail(series.ID); d.Next == nil || !d.Next.StartsAt.Equal(at(2, 18)) {
		t.Fatalf("series %+v", d.Next)
	}
}

// Private events (busy or not) and deleted events answer exactly like missing ones.
func TestPublicEventDetailHidden(t *testing.T) {
	x := newHarness(t)
	pub, priv := x.seed()
	busy := x.create("u1", event.Details{Title: "Réservation", StartsAt: at(8, 9), EndsAt: at(8, 10),
		SiteID: "paris", ShowAsBusy: true})
	x.authz.Grant("u1", PermDelete, authzclient.Scope{Sites: []string{"paris"}})
	x.Expect(x.Call(http.MethodDelete, "/v1/events/"+pub.ID, "u1", nil), http.StatusNoContent, nil)

	missing := x.Call(http.MethodGet, "/v1/public/events/01J0000000000000000000000Z", "", nil)
	x.Expect(missing, http.StatusNotFound, nil)
	for _, id := range []string{priv.ID, busy.ID, pub.ID} {
		w := x.Call(http.MethodGet, "/v1/public/events/"+id, "", nil)
		x.Expect(w, http.StatusNotFound, nil)
		if stripInstance(t, w) != stripInstance(t, missing) || w.Header().Get("Content-Type") != missing.Header().Get("Content-Type") ||
			w.Header().Get("Cache-Control") != missing.Header().Get("Cache-Control") {
			t.Fatalf("%s distinguishable: %s / %s", id, w.Body, missing.Body)
		}
		if testkit.Code(w) != "event_not_found" {
			t.Fatalf("code %q", testkit.Code(w))
		}
	}
}

// stripInstance returns the problem body without its per-request instance.
func stripInstance(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	delete(m, "instance")
	b, _ := json.Marshal(m)
	return string(b)
}
