package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/audit/internal/store"
)

type fakeStore struct {
	recs   []audit.Record
	filter store.Filter
	err    error
	getErr error
	found  bool
}

func (f *fakeStore) Query(_ context.Context, fl store.Filter, limit int) ([]audit.Record, error) {
	f.filter = fl
	return f.recs[:min(limit, len(f.recs))], f.err
}

func (f *fakeStore) Get(context.Context, string) (audit.Record, bool, error) {
	if !f.found {
		return audit.Record{}, false, f.getErr
	}
	return f.recs[0], true, f.getErr
}

type fakeAuthz struct{ deny bool }

func (a fakeAuthz) Check(_ context.Context, perm string, target arn.ARN, _ ...arn.ARN) error {
	if a.deny || perm != Permission || target.String() != "atl:audit:*:record/*" {
		return problem.Forbidden("denied")
	}
	return nil
}

func setup(st *fakeStore, deny bool) http.Handler {
	s := httpx.New(config.Common{Service: "audit", Env: config.EnvTest}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	(&Handler{Store: st, Authz: fakeAuthz{deny: deny}}).Register(s.Engine)
	return s.Engine
}

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func TestList(t *testing.T) {
	st := &fakeStore{recs: []audit.Record{{ID: "3"}, {ID: "2"}, {ID: "1"}}}
	h := setup(st, false)
	w := get(h, "/v1/audit/records?limit=2&actor_id=u1&from=2026-01-01T00:00:00Z")
	var page pagination.Page[audit.Record]
	_ = json.Unmarshal(w.Body.Bytes(), &page)
	if w.Code != http.StatusOK || len(page.Items) != 2 || page.NextCursor == "" || st.filter.ActorID != "u1" || st.filter.From.IsZero() {
		t.Fatalf("list: %d %s %+v", w.Code, w.Body, st.filter)
	}
	get(h, "/v1/audit/records?cursor="+page.NextCursor)
	if st.filter.Before != "2" {
		t.Fatalf("cursor not applied: %+v", st.filter)
	}
	if w := get(h, "/v1/audit/records?limit=0"); w.Code != http.StatusBadRequest {
		t.Fatalf("bad limit: %d", w.Code)
	}
	if w := get(h, "/v1/audit/records?from=yesterday"); w.Code != http.StatusBadRequest && w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("bad date: %d", w.Code)
	}
	st.err = errors.New("down")
	if w := get(h, "/v1/audit/records"); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("store down: %d", w.Code)
	}
	if w := get(setup(st, true), "/v1/audit/records"); w.Code != http.StatusForbidden {
		t.Fatalf("denied: %d", w.Code)
	}
}

func TestGet(t *testing.T) {
	st := &fakeStore{recs: []audit.Record{{ID: "1"}}}
	h := setup(st, false)
	if w := get(h, "/v1/audit/records/1"); w.Code != http.StatusNotFound {
		t.Fatalf("not found: %d", w.Code)
	}
	st.found = true
	w := get(h, "/v1/audit/records/1")
	if w.Code != http.StatusOK || !json.Valid(w.Body.Bytes()) {
		t.Fatalf("found: %d", w.Code)
	}
	st.getErr = errors.New("tampered")
	if w := get(h, "/v1/audit/records/1"); w.Code != http.StatusConflict {
		t.Fatalf("tampered: %d", w.Code)
	}
	st.found = false
	if w := get(h, "/v1/audit/records/1"); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("down: %d", w.Code)
	}
}
