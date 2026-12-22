package api

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/search/internal/access"
	"github.com/Atelier-Epita/intranet/services/search/internal/index"
	"github.com/Atelier-Epita/intranet/services/search/internal/model"
	"github.com/Atelier-Epita/intranet/services/search/internal/store"
)

type authz struct{ *testkit.Authz }

func (authz) Roles(context.Context) (authzclient.Roles, error) { return authzclient.Roles{}, nil }

type searcher struct {
	last index.Query
	err  error
}

func (s *searcher) Search(_ context.Context, q index.Query) (index.Page, error) {
	s.last = q
	if s.err != nil || q.Text == "none" {
		return index.Page{}, s.err
	}
	return index.Page{Items: []model.Result{{Type: model.TypeItem, ID: "I1", Title: "Perceuse", URL: "/app/inventory/I1"}},
		Next: &pagination.Cursor{ID: "item:I1", Key: "1.5"}}, nil
}

func setup(t *testing.T, jobs *store.Store) (*testkit.API, *searcher, *testkit.Authz) {
	s, a := &searcher{}, testkit.NewAuthz()
	return testkit.NewAPI(t, func(r gin.IRouter) { (&Handler{Index: s, Jobs: jobs, Authz: authz{a}}).Register(r) }), s, a
}

func TestSearch(t *testing.T) {
	api, s, a := setup(t, nil)
	a.Grant("u1", access.PermItemRead, authzclient.Scope{All: true})
	get := func(query, user string, status int, out any) {
		t.Helper()
		api.Expect(api.Call(http.MethodGet, "/v1/search?"+query, user, nil), status, out)
	}
	var body struct {
		Items      []model.Result `json:"items"`
		NextCursor string         `json:"next_cursor"`
	}
	get("q=%20perc%20%20eu&types=item,event,item&limit=50", "u1", http.StatusOK, &body)
	if len(body.Items) != 1 || body.NextCursor == "" {
		t.Fatalf("search: %+v", body)
	}
	if s.last.Text != "perc eu" || s.last.Limit != MaxLimit || len(s.last.Filters) != 2 {
		t.Fatalf("query: %+v", s.last)
	}
	get("q=perc&cursor="+url.QueryEscape(body.NextCursor), "u1", http.StatusOK, nil)
	if s.last.After == nil || s.last.Limit != DefaultLimit {
		t.Fatalf("cursor: %+v", s.last)
	}
	get("q=none", "u1", http.StatusOK, &body)
	if body.Items == nil || len(body.Items) != 0 {
		t.Fatalf("empty results must be a list: %+v", body)
	}
	for _, q := range []string{"q=a", "q=ab&types=factures", "q=ab&limit=0", "q=ab&limit=x", "q=" + strings.Repeat("a", 201)} {
		get(q, "u1", http.StatusUnprocessableEntity, nil)
	}
	get("q=ab&cursor=!!!", "u1", http.StatusBadRequest, nil)
	get("q=ab", "", http.StatusUnauthorized, nil)
	s.err = errors.New("boom")
	get("q=ab", "u1", http.StatusInternalServerError, nil)
	a.Fail = true
	get("q=ab", "u1", http.StatusServiceUnavailable, nil)
}

func TestReindex(t *testing.T) {
	client, db := mongotest.Start(t)
	api, _, a := setup(t, store.New(client, db))
	const path = "/v1/search/reindex"
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		api.Expect(api.Call(method, path, "", nil), http.StatusUnauthorized, nil)
		api.Expect(api.Call(method, path, "u1", nil), http.StatusForbidden, nil)
	}
	if n := len(testkit.Outbox{DB: db}.Audits(t, "search.index.reindex")); n != 0 {
		t.Fatalf("refused reindex recorded: %d", n)
	}
	a.Grant("admin", access.PermReindex, authzclient.Scope{All: true})
	for _, step := range []struct {
		method, want string
		status       int
	}{
		{http.MethodGet, store.StatusIdle, http.StatusOK},
		{http.MethodPost, store.StatusPending, http.StatusAccepted},
		{http.MethodGet, store.StatusPending, http.StatusOK},
	} {
		var j store.Job
		api.Expect(api.Call(step.method, path, "admin", nil), step.status, &j)
		if j.Status != step.want {
			t.Fatalf("%s: %+v", step.method, j)
		}
	}
}
