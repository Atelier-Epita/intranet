package delegate

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

const owner = "atl:borrowing:paris:sheet/01JAAAAAAAAAAAAAAAAAAAAAAA"

func ctx() context.Context {
	p := principal.Principal{ID: "u", Kind: principal.KindUser, RequestID: "rid"}
	return principal.WithToken(principal.WithContext(context.Background(), p), "tok")
}

func TestAuthorize(t *testing.T) {
	var got Request
	status := http.StatusNoContent
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != Path || r.Header.Get(principal.Header) != "tok" ||
			r.Header.Get("X-Request-Id") != "rid" || r.Header.Get("Content-Type") != "application/json" {
			w.WriteHeader(http.StatusTeapot)
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(status)
	}))
	defer srv.Close()
	c := New(map[string]string{"borrowing": srv.URL}, time.Second)
	if !c.Handles("borrowing") || c.Handles("inventory") || (*Client)(nil).Handles("borrowing") {
		t.Fatal("handles")
	}
	if err := c.Authorize(ctx(), "borrowing", owner, nil, ActionWrite); err != nil {
		t.Fatal(err)
	}
	if got.Owner != owner || got.Action != ActionWrite || got.Parents == nil {
		t.Fatalf("request: %+v", got)
	}
	if err := c.Authorize(ctx(), "borrowing", owner, []string{"p"}, ActionRead); err != nil || got.Action != ActionRead || got.Parents[0] != "p" {
		t.Fatalf("read: %v %+v", err, got)
	}
	for s, want := range map[int]int{
		http.StatusForbidden: 403, http.StatusNotFound: 403, http.StatusUnauthorized: 403,
		http.StatusInternalServerError: 503, http.StatusOK: 503, http.StatusBadRequest: 503,
	} {
		status = s
		if err := c.Authorize(ctx(), "borrowing", owner, nil, ActionRead); problem.From(err).Status != want {
			t.Fatalf("status %d: %v", s, err)
		}
	}
	if err := c.Authorize(ctx(), "inventory", owner, nil, ActionRead); problem.From(err).Status != 403 {
		t.Fatalf("unconfigured: %v", err)
	}
}

func TestAuthorizeUnavailable(t *testing.T) {
	block := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-block }))
	defer srv.Close()
	defer close(block)
	c := New(map[string]string{"borrowing": srv.URL}, 50*time.Millisecond)
	if err := c.Authorize(ctx(), "borrowing", owner, nil, ActionRead); problem.From(err).Status != 503 {
		t.Fatalf("timeout: %v", err)
	}
	c = New(map[string]string{"borrowing": "http://bad host"}, time.Second)
	if err := c.Authorize(ctx(), "borrowing", owner, nil, ActionRead); problem.From(err).Status != 500 {
		t.Fatalf("bad url: %v", err)
	}
}
