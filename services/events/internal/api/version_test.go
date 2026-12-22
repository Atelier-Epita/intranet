package api

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
)

func TestOptimisticConcurrency(t *testing.T) {
	x := newHarness(t)
	pub, priv := x.seed()
	path := "/v1/events/" + pub.ID
	// Two editors load version 1; the first exclusion wins, the second is rejected.
	skip := func(d int) map[string]any {
		return map[string]any{"version": 1, "recurrence": map[string]any{
			"rrule": "FREQ=WEEKLY", "exdates": []time.Time{at(d, 18)}}}
	}
	var e event.Event
	x.Expect(x.Call(http.MethodPatch, path, "u1", skip(13)), http.StatusOK, &e)
	if e.Version != 2 || len(e.Recurrence.ExDates) != 1 {
		t.Fatalf("first exclusion %+v", e)
	}
	w := x.Call(http.MethodPatch, path, "u1", skip(20))
	if w.Code != http.StatusConflict || testkit.Code(w) != "version_conflict" {
		t.Fatalf("stale patch: %d %s", w.Code, w.Body)
	}
	// Even an empty patch is rejected when stale; the current version is accepted.
	x.Expect(x.Call(http.MethodPatch, path, "u1", map[string]any{"version": 1}), http.StatusConflict, nil)
	x.Expect(x.Call(http.MethodPatch, path, "u1", map[string]any{"version": 2}), http.StatusOK, nil)
	// Without a version the last write wins (backward compatible).
	x.Expect(x.Call(http.MethodPatch, path, "u1", map[string]any{"title": "Libre"}), http.StatusOK, &e)
	if e.Version != 3 {
		t.Fatalf("unversioned patch %+v", e)
	}
	// If-Match is accepted when the body has no version; the body version wins otherwise.
	x.Expect(x.Call(http.MethodPatch, path, "u1", strings.NewReader(`{"title":"x"}`), "If-Match", `"2"`), http.StatusConflict, nil)
	x.Expect(x.Call(http.MethodPatch, path, "u1", strings.NewReader(`{"title":"x","version":3}`), "If-Match", `"2"`), http.StatusOK, nil)
	x.Expect(x.Call(http.MethodPatch, path, "u1", strings.NewReader(`{"title":"y"}`), "If-Match", "abc"), http.StatusBadRequest, nil)

	// DELETE: ?version= or If-Match (plain, quoted or weak).
	x.Expect(x.Call(http.MethodDelete, path+"?version=1", "u1", nil), http.StatusConflict, nil)
	x.Expect(x.Call(http.MethodDelete, path+"?version=0", "u1", nil), http.StatusBadRequest, nil)
	x.Expect(x.Call(http.MethodDelete, path+"?version=x", "u1", nil), http.StatusBadRequest, nil)
	x.Expect(x.Call(http.MethodDelete, path, "u1", nil, "If-Match", `W/"3"`), http.StatusConflict, nil)
	x.Expect(x.Call(http.MethodDelete, path, "u1", nil, "If-Match", `"4"`), http.StatusNoContent, nil)
	// Unauthorized callers learn nothing about the version.
	x.Expect(x.Call(http.MethodDelete, "/v1/events/"+priv.ID+"?version=9", "u2", nil), http.StatusNotFound, nil)
	x.Expect(x.Call(http.MethodDelete, "/v1/events/"+priv.ID+"?version=1", "u1", nil), http.StatusNoContent, nil)
}
