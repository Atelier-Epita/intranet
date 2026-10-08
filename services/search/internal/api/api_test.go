package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/search/internal/index"
	"github.com/Atelier-Epita/intranet/services/search/internal/model"
	"github.com/Atelier-Epita/intranet/services/search/internal/store"
)

type authz struct {
	allowed bool
	fail    bool
}

func (a *authz) Lookup(context.Context, string) (authzclient.Scope, error) {
	if a.fail {
		return authzclient.Scope{}, problem.Unavailable("down")
	}
	return authzclient.Scope{All: true}, nil
}

func (a *authz) Roles(context.Context) (authzclient.Roles, error) { return authzclient.Roles{}, nil }

func (a *authz) Check(context.Context, string, arn.ARN, ...arn.ARN) error {
	if a.allowed {
		return nil
	}
	return problem.Forbidden("denied")
}

type searcher struct {
	last index.Query
	err  error
}

func (s *searcher) Search(_ context.Context, q index.Query) (index.Page, error) {
	s.last = q
	if s.err != nil {
		return index.Page{}, s.err
	}
	if q.Text == "none" {
		return index.Page{}, nil
	}
	return index.Page{Items: []model.Result{{Type: model.TypeItem, ID: "I1", Title: "Perceuse", URL: "/app/inventory/I1"}},
		Next: &pagination.Cursor{ID: "item:I1", Key: "1.5"}}, nil
}

type jobs struct{ err error }

func (j *jobs) Request(context.Context) (store.Job, error) {
	return store.Job{Status: store.StatusPending}, j.err
}
func (j *jobs) Get(context.Context) (store.Job, error) {
	return store.Job{Status: store.StatusIdle}, j.err
}

func setup(anonymous bool) (*gin.Engine, *searcher, *authz, *jobs) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(httpx.Problems(slog.New(slog.NewTextHandler(io.Discard, nil))), func(c *gin.Context) {
		if !anonymous {
			ctx := principal.WithContext(c.Request.Context(), principal.Principal{ID: "u1", Kind: principal.KindUser})
			c.Request = c.Request.WithContext(ctx)
		}
		c.Next()
	})
	s, a, j := &searcher{}, &authz{}, &jobs{}
	(&Handler{Index: s, Jobs: j, Authz: a}).Register(r)
	return r, s, a, j
}

func do(r *gin.Engine, method, url string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequestWithContext(context.Background(), method, url, nil))
	return w
}

func TestSearch(t *testing.T) {
	r, s, a, _ := setup(false)
	w := do(r, http.MethodGet, "/v1/search?q=%20perc%20%20eu&types=item,event,item&limit=50")
	var body struct {
		Items      []model.Result `json:"items"`
		NextCursor string         `json:"next_cursor"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &body) != nil || len(body.Items) != 1 || body.NextCursor == "" {
		t.Fatalf("search: %d %s", w.Code, w.Body)
	}
	if s.last.Text != "perc eu" || s.last.Limit != MaxLimit || len(s.last.Filters) != 2 {
		t.Fatalf("query: %+v", s.last)
	}
	if w := do(r, http.MethodGet, "/v1/search?q=perc&cursor="+body.NextCursor); w.Code != http.StatusOK || s.last.After == nil || s.last.Limit != DefaultLimit {
		t.Fatalf("cursor: %d", w.Code)
	}
	if w := do(r, http.MethodGet, "/v1/search?q=none"); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"items":[]`) {
		t.Fatalf("empty: %s", w.Body)
	}
	for _, q := range []string{"q=a", "q=ab&types=factures", "q=ab&limit=0", "q=ab&limit=x", "q=" + strings.Repeat("a", 201)} {
		if w := do(r, http.MethodGet, "/v1/search?"+q); w.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s: %d", q, w.Code)
		}
	}
	if w := do(r, http.MethodGet, "/v1/search?q=ab&cursor=!!!"); w.Code != http.StatusBadRequest {
		t.Errorf("bad cursor: %d", w.Code)
	}
	a.fail = true
	if w := do(r, http.MethodGet, "/v1/search?q=ab"); w.Code != http.StatusServiceUnavailable {
		t.Errorf("authz down: %d", w.Code)
	}
	a.fail, s.err = false, errors.New("boom")
	if w := do(r, http.MethodGet, "/v1/search?q=ab"); w.Code != http.StatusInternalServerError {
		t.Errorf("index error: %d", w.Code)
	}
	anon, _, _, _ := setup(true)
	if w := do(anon, http.MethodGet, "/v1/search?q=ab"); w.Code != http.StatusUnauthorized {
		t.Errorf("anonymous: %d", w.Code)
	}
}

func TestReindex(t *testing.T) {
	r, _, a, j := setup(false)
	if w := do(r, http.MethodPost, "/v1/search/reindex"); w.Code != http.StatusForbidden {
		t.Fatalf("denied: %d", w.Code)
	}
	a.allowed = true
	if w := do(r, http.MethodPost, "/v1/search/reindex"); w.Code != http.StatusAccepted || !strings.Contains(w.Body.String(), "pending") {
		t.Fatalf("request: %d %s", w.Code, w.Body)
	}
	if w := do(r, http.MethodGet, "/v1/search/reindex"); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "idle") {
		t.Fatalf("status: %d", w.Code)
	}
	j.err = problem.Unavailable("down")
	for _, m := range []string{http.MethodGet, http.MethodPost} {
		if w := do(r, m, "/v1/search/reindex"); w.Code != http.StatusServiceUnavailable {
			t.Fatalf("%s store down: %d", m, w.Code)
		}
	}
}
