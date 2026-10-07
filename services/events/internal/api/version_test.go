package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/events/internal/event"
)

// callIfMatch performs a request as user with an If-Match header.
func (x *harness) callIfMatch(method, path, user, ifMatch, body string) *httptest.ResponseRecorder {
	x.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Test-User", user)
	req.Header.Set("If-Match", ifMatch)
	w := httptest.NewRecorder()
	x.srv.ServeHTTP(w, req)
	return w
}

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
	x.expect(x.call(http.MethodPatch, path, "u1", skip(13)), http.StatusOK, &e)
	if e.Version != 2 || len(e.Recurrence.ExDates) != 1 {
		t.Fatalf("first exclusion %+v", e)
	}
	w := x.call(http.MethodPatch, path, "u1", skip(20))
	if w.Code != http.StatusConflict || code(w) != "version_conflict" {
		t.Fatalf("stale patch: %d %s", w.Code, w.Body)
	}
	// Even an empty patch is rejected when stale; the current version is accepted.
	x.expect(x.call(http.MethodPatch, path, "u1", map[string]any{"version": 1}), http.StatusConflict, nil)
	x.expect(x.call(http.MethodPatch, path, "u1", map[string]any{"version": 2}), http.StatusOK, nil)
	// Without a version the last write wins (backward compatible).
	x.expect(x.call(http.MethodPatch, path, "u1", map[string]any{"title": "Libre"}), http.StatusOK, &e)
	if e.Version != 3 {
		t.Fatalf("unversioned patch %+v", e)
	}
	// If-Match is accepted when the body has no version; the body version wins otherwise.
	x.expect(x.callIfMatch(http.MethodPatch, path, "u1", `"2"`, `{"title":"x"}`), http.StatusConflict, nil)
	x.expect(x.callIfMatch(http.MethodPatch, path, "u1", `"2"`, `{"title":"x","version":3}`), http.StatusOK, nil)
	x.expect(x.callIfMatch(http.MethodPatch, path, "u1", "abc", `{"title":"y"}`), http.StatusBadRequest, nil)

	// DELETE: ?version= or If-Match (plain, quoted or weak).
	x.expect(x.call(http.MethodDelete, path+"?version=1", "u1", nil), http.StatusConflict, nil)
	x.expect(x.call(http.MethodDelete, path+"?version=0", "u1", nil), http.StatusBadRequest, nil)
	x.expect(x.call(http.MethodDelete, path+"?version=x", "u1", nil), http.StatusBadRequest, nil)
	x.expect(x.callIfMatch(http.MethodDelete, path, "u1", `W/"3"`, ""), http.StatusConflict, nil)
	x.expect(x.callIfMatch(http.MethodDelete, path, "u1", `"4"`, ""), http.StatusNoContent, nil)
	// Unauthorized callers learn nothing about the version.
	x.expect(x.call(http.MethodDelete, "/v1/events/"+priv.ID+"?version=9", "u2", nil), http.StatusNotFound, nil)
	x.expect(x.call(http.MethodDelete, "/v1/events/"+priv.ID+"?version=1", "u1", nil), http.StatusNoContent, nil)
}
