package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/audit/internal/store"
)

type fakeStore struct {
	recs   []audit.Record
	filter store.Filter
	own    string // user given to Own
	err    error
	getErr error
	found  bool
}

func (f *fakeStore) Query(_ context.Context, fl store.Filter, limit int) ([]audit.Record, error) {
	f.filter = fl
	return f.recs[:min(limit, len(f.recs))], f.err
}

func (f *fakeStore) Own(_ context.Context, userID, before string, limit int) ([]audit.Record, error) {
	f.own, f.filter.Before = userID, before
	return f.recs[:min(limit, len(f.recs))], f.err
}

func (f *fakeStore) Get(context.Context, string) (audit.Record, bool, error) {
	if !f.found {
		return audit.Record{}, false, f.getErr
	}
	return f.recs[0], true, f.getErr
}

// setup serves st; the user "auditor" may read the whole audit log, "site" only a part of it.
func setup(t *testing.T, st *fakeStore) func(user, path string) *httptest.ResponseRecorder {
	authz := testkit.NewAuthz()
	authz.Grant("auditor", Permission, authzclient.Scope{All: true})
	authz.Grant("site", Permission, authzclient.Scope{Sites: []string{"paris"}})
	a := testkit.NewAPI(t, func(r gin.IRouter) { (&Handler{Store: st, Authz: authz}).Register(r) })
	return func(user, path string) *httptest.ResponseRecorder {
		return a.Call(http.MethodGet, "/v1/audit/records"+path, user, nil)
	}
}

func TestList(t *testing.T) {
	st := &fakeStore{recs: []audit.Record{{ID: "3"}, {ID: "2"}, {ID: "1"}}}
	get := setup(t, st)
	w := get("auditor", "?limit=2&actor_id=u1&from=2026-01-01T00:00:00Z")
	var page pagination.Page[audit.Record]
	_ = json.Unmarshal(w.Body.Bytes(), &page)
	if w.Code != http.StatusOK || len(page.Items) != 2 || page.NextCursor == "" || st.filter.ActorID != "u1" || st.filter.From.IsZero() {
		t.Fatalf("list: %d %s %+v", w.Code, w.Body, st.filter)
	}
	get("auditor", "?cursor="+page.NextCursor)
	if st.filter.Before != "2" {
		t.Fatalf("cursor not applied: %+v", st.filter)
	}
	if w := get("auditor", "?limit=0"); w.Code != http.StatusBadRequest {
		t.Fatalf("bad limit: %d", w.Code)
	}
	if w := get("auditor", "?from=yesterday"); w.Code != http.StatusBadRequest && w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("bad date: %d", w.Code)
	}
	st.err = errors.New("down")
	if w := get("auditor", ""); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("store down: %d", w.Code)
	}
}

func TestDenied(t *testing.T) {
	get := setup(t, &fakeStore{recs: []audit.Record{{ID: "1"}}, found: true})
	for _, path := range []string{"", "/1"} {
		for user, want := range map[string]int{"": http.StatusUnauthorized, "member": http.StatusForbidden, "site": http.StatusForbidden} {
			if w := get(user, path); w.Code != want {
				t.Errorf("%q %q: %d, want %d", user, path, w.Code, want)
			}
		}
	}
}

func TestGet(t *testing.T) {
	st := &fakeStore{recs: []audit.Record{{ID: "1"}}}
	get := setup(t, st)
	if w := get("auditor", "/1"); w.Code != http.StatusNotFound {
		t.Fatalf("not found: %d", w.Code)
	}
	st.found = true
	w := get("auditor", "/1")
	if w.Code != http.StatusOK || !json.Valid(w.Body.Bytes()) {
		t.Fatalf("found: %d", w.Code)
	}
	st.getErr = errors.New("tampered")
	if w := get("auditor", "/1"); w.Code != http.StatusConflict {
		t.Fatalf("tampered: %d", w.Code)
	}
	st.found = false
	if w := get("auditor", "/1"); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("down: %d", w.Code)
	}
}
