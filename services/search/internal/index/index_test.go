package index

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/search/internal/model"
)

// fakeOS answers with the status and body registered for "METHOD /path" (200 {} otherwise).
type fakeOS struct {
	answers map[string]struct {
		status int
		body   string
	}
	bodies map[string]string
}

func (f *fakeOS) on(route string, status int, body string) {
	f.answers[route] = struct {
		status int
		body   string
	}{status, body}
}

func newFake(t *testing.T) (*Index, *fakeOS) {
	f := &fakeOS{answers: map[string]struct {
		status int
		body   string
	}{}, bodies: map[string]string{}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		route := r.Method + " " + r.URL.Path
		b, _ := io.ReadAll(r.Body)
		f.bodies[route] = string(b)
		w.Header().Set("Content-Type", "application/json")
		if a, ok := f.answers[route]; ok {
			w.WriteHeader(a.status)
			_, _ = w.Write([]byte(a.body))
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)
	x, err := New([]string{srv.URL}, "idx")
	if err != nil {
		t.Fatal(err)
	}
	return x, f
}

func TestNewInvalidAddress(t *testing.T) {
	if _, err := New([]string{"://"}, "idx"); err == nil {
		t.Fatal("invalid address must fail")
	}
}

type failing struct{}

func (failing) Perform(*http.Request) (*http.Response, error) { return nil, errors.New("down") }

func TestEnsure(t *testing.T) {
	ctx := context.Background()
	x, f := newFake(t)
	if created, err := x.Ensure(ctx); err != nil || !created {
		t.Fatalf("created: %v %v", created, err)
	}
	if !strings.Contains(f.bodies["PUT /_index_template/idx"], `"idx*"`) {
		t.Fatal("template pattern")
	}
	f.on("PUT /idx", http.StatusBadRequest, `{"error":{"type":"resource_already_exists_exception"}}`)
	if created, err := x.Ensure(ctx); err != nil || created {
		t.Fatalf("exists: %v %v", created, err)
	}
	f.on("PUT /idx", http.StatusInternalServerError, `boom`)
	if _, err := x.Ensure(ctx); err == nil {
		t.Fatal("create error expected")
	}
	f.on("PUT /_index_template/idx", http.StatusBadRequest, `bad`)
	if _, err := x.Ensure(ctx); err == nil {
		t.Fatal("template error expected")
	}
}

func TestWrites(t *testing.T) {
	ctx := context.Background()
	x, f := newFake(t)
	x.Now = func() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }
	d := model.Document{Type: model.TypeItem, ID: "I1", Title: "Perceuse"}
	if err := x.Upsert(ctx, d, 5); err != nil || !strings.Contains(f.bodies["PUT /idx/_doc/item:I1"], `"key":"item:I1"`) {
		t.Fatalf("upsert: %v %s", err, f.bodies["PUT /idx/_doc/item:I1"])
	}
	f.on("PUT /idx/_doc/item:I1", http.StatusConflict, `{}`)
	if err := x.Upsert(ctx, d, 5); err != nil {
		t.Fatal("conflicts are ignored")
	}
	f.on("PUT /idx/_doc/item:I1", http.StatusInternalServerError, `{}`)
	if err := x.Upsert(ctx, d, 5); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("upsert error: %v", err)
	}
	for _, s := range []int{http.StatusOK, http.StatusNotFound, http.StatusConflict} {
		f.on("DELETE /idx/_doc/item:I1", s, `{}`)
		if err := x.Delete(ctx, model.TypeItem, "I1", 5); err != nil {
			t.Fatalf("delete %d: %v", s, err)
		}
	}
	f.on("DELETE /idx/_doc/item:I1", http.StatusBadGateway, `{}`)
	if err := x.Delete(ctx, model.TypeItem, "I1", 5); err == nil {
		t.Fatal("delete error expected")
	}
	if err := x.EraseMember(ctx, "u1"); err != nil || !strings.Contains(f.bodies["POST /idx/_update_by_query"], "invitee_ids") {
		t.Fatalf("erase: %v", err)
	}
	f.on("POST /idx/_update_by_query", http.StatusInternalServerError, `{}`)
	if err := x.EraseMember(ctx, "u1"); err == nil {
		t.Fatal("erase update error expected")
	}
	f.on("POST /idx/_delete_by_query", http.StatusInternalServerError, `{}`)
	if err := x.EraseMember(ctx, "u1"); err == nil {
		t.Fatal("erase delete error expected")
	}
	if err := x.PurgeStale(ctx, model.TypeItem, time.Now()); err == nil {
		t.Fatal("purge error expected")
	}
	x.Client = failing{}
	if err := x.Ping(ctx); err == nil {
		t.Fatal("ping error expected")
	}
	if err := x.do(ctx, http.MethodPost, "/", func() {}, nil); err == nil {
		t.Fatal("unmarshalable body accepted")
	}
}

func TestSearch(t *testing.T) {
	ctx := context.Background()
	x, f := newFake(t)
	filters := []any{term("type", model.TypeItem)}
	if p, err := x.Search(ctx, Query{Text: "  ", Filters: filters, Limit: 2}); err != nil || len(p.Items) != 0 {
		t.Fatal("blank query")
	}
	f.on("POST /idx/_search", http.StatusOK, `{"hits":{"hits":[
		{"_source":{"type":"item","id":"1","title":"A","url":"/a"},"sort":[2.5,"item:1"]},
		{"_source":{"type":"item","id":"2","title":"B","url":"/b"},"sort":[1.5,"item:2"]},
		{"_source":{"type":"item","id":"3","title":"C","url":"/c"},"sort":[1.0,"item:3"]}]}}`)
	p, err := x.Search(ctx, Query{Text: "a", Filters: filters, Limit: 2, After: &pagination.Cursor{ID: "item:0", Key: "3"}})
	if err != nil || len(p.Items) != 2 || p.Next == nil || p.Next.ID != "item:2" || p.Next.Key != "1.5" {
		t.Fatalf("page: %+v %+v %v", p.Items, p.Next, err)
	}
	if !strings.Contains(f.bodies["POST /idx/_search"], `"search_after":[3,"item:0"]`) {
		t.Fatalf("search_after: %s", f.bodies["POST /idx/_search"])
	}
	if p, _ := x.Search(ctx, Query{Text: "a", Filters: filters, Limit: 5}); p.Next != nil || len(p.Items) != 3 {
		t.Fatal("last page")
	}
	f.on("POST /idx/_search", http.StatusBadRequest, `{}`)
	if _, err := x.Search(ctx, Query{Text: "a", Filters: filters, Limit: 2}); problem.From(err).Status != http.StatusBadRequest {
		t.Fatalf("bad query: %v", err)
	}
	f.on("POST /idx/_search", http.StatusInternalServerError, `{}`)
	if _, err := x.Search(ctx, Query{Text: "a", Filters: filters, Limit: 2}); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("unavailable: %v", err)
	}
	if cursorOf([]any{"x", "k"}) != nil || cursorOf([]any{1.0}) != nil || cursorOf([]any{1.0, ""}) != nil {
		t.Fatal("invalid sort values")
	}
}
