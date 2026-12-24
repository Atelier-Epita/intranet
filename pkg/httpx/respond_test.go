package httpx

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

func TestPages(t *testing.T) {
	s := newTestServer()
	all := []string{"a", "b", "c"}
	s.Engine.GET("/l", func(c *gin.Context) {
		limit, after, ok := PageParams(c)
		if !ok {
			return
		}
		var err error
		if after == "c" {
			err = problem.Unavailable("down")
		}
		items := all
		if after == "b" {
			items = all[2:]
		}
		WritePage(c, items[:min(len(items), limit+1)], err, limit, func(s string) string { return s })
	})
	var p pagination.Page[string]
	w := do(s, http.MethodGet, "/l?limit=2", "")
	if _ = json.Unmarshal(w.Body.Bytes(), &p); w.Code != http.StatusOK || len(p.Items) != 2 || p.NextCursor == "" {
		t.Fatalf("first page: %d %s", w.Code, w.Body)
	}
	if w := do(s, http.MethodGet, "/l?limit=2&cursor="+p.NextCursor, ""); w.Body.String() != `{"items":["c"]}` {
		t.Fatalf("last page: %s", w.Body)
	}
	for query, status := range map[string]int{
		"limit=0":  http.StatusBadRequest,
		"cursor=?": http.StatusBadRequest,
		"cursor=" + pagination.Cursor{ID: "c"}.Encode(): http.StatusServiceUnavailable,
	} {
		if w := do(s, http.MethodGet, "/l?"+query, ""); w.Code != status {
			t.Errorf("%s: %d, want %d", query, w.Code, status)
		}
	}
}

func TestWrite(t *testing.T) {
	s := newTestServer()
	conflict := problem.Conflict("taken", "already taken")
	for path, err := range map[string]error{"/ok": nil, "/ko": conflict} {
		s.Engine.POST(path, func(c *gin.Context) { Write(c, http.StatusCreated, "v", err) })
		s.Engine.DELETE(path, func(c *gin.Context) { NoContent(c, err) })
	}
	if w := do(s, http.MethodPost, "/ok", ""); w.Code != http.StatusCreated || w.Body.String() != `"v"` {
		t.Fatalf("write: %d %s", w.Code, w.Body)
	}
	if w := do(s, http.MethodDelete, "/ok", ""); w.Code != http.StatusNoContent {
		t.Fatalf("no content: %d", w.Code)
	}
	for _, method := range []string{http.MethodPost, http.MethodDelete} {
		if w := do(s, method, "/ko", ""); w.Code != http.StatusConflict {
			t.Fatalf("%s error: %d %s", method, w.Code, w.Body)
		}
	}
}

func TestSortedPages(t *testing.T) {
	s := newTestServer()
	s.Engine.GET("/l", func(c *gin.Context) {
		limit, after, order, ok := SortParams(c, pagination.Sortable{"name": {Key: "name"}})
		if !ok {
			return
		}
		var items []string
		if order != nil && order.After == nil {
			items = []string{"b", "a"}[:min(2, limit+1)]
			order.SetNext("b", "b")
		} else if order == nil {
			items = []string{after}
		}
		WriteSorted(c, items, nil, limit, order, func(s string) string { return s })
	})
	var p pagination.Page[string]
	w := do(s, http.MethodGet, "/l?limit=1&sort=-name", "")
	if _ = json.Unmarshal(w.Body.Bytes(), &p); w.Code != http.StatusOK || len(p.Items) != 1 || p.NextCursor == "" {
		t.Fatalf("first page: %d %s", w.Code, w.Body)
	}
	if w := do(s, http.MethodGet, "/l?sort=-name&cursor="+p.NextCursor, ""); w.Body.String() != `{"items":[]}` {
		t.Fatalf("last page: %s", w.Body)
	}
	if w := do(s, http.MethodGet, "/l?cursor="+pagination.Cursor{ID: "z"}.Encode(), ""); w.Body.String() != `{"items":["z"]}` {
		t.Fatalf("ID order: %s", w.Body)
	}
	for query, status := range map[string]int{
		"sort=secret": http.StatusUnprocessableEntity, "sort=name&cursor=" + p.NextCursor: http.StatusBadRequest,
		"cursor=" + p.NextCursor: http.StatusBadRequest, "limit=0": http.StatusBadRequest,
	} {
		if w := do(s, http.MethodGet, "/l?"+query, ""); w.Code != status {
			t.Errorf("%s: %d, want %d", query, w.Code, status)
		}
	}
}
