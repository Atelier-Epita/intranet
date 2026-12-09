package gateway

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestDoForwardsCallerAndRequest(t *testing.T) {
	var got *http.Request
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"1"}`))
	}))
	defer srv.Close()
	c := New(srv.URL, time.Second)
	res, err := c.Do(context.Background(), Caller{Token: "tok", ForwardedFor: "203.0.113.1", RequestID: "rid"},
		Request{Method: http.MethodPost, Path: "/v1/x", Query: url.Values{"a": {"b c"}}, Body: []byte(`{"k":1}`), Admin: true})
	if err != nil || !res.OK() || string(res.Body) != `{"id":"1"}` || res.ContentType != "application/json" {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
	h := got.Header
	if got.URL.String() != "/v1/x?a=b+c" || body != `{"k":1}` || h.Get("Authorization") != "Bearer tok" ||
		h.Get("X-Forwarded-For") != "203.0.113.1" || h.Get("X-Request-Id") != "rid" || h.Get("X-Atl-Admin-Mode") != "1" ||
		h.Get("Content-Type") != "application/json" {
		t.Errorf("request = %s %v body=%s", got.URL, h, body)
	}
}

func TestDoMinimalRequest(t *testing.T) {
	var got http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	res, err := New(srv.URL, time.Second).Do(context.Background(), Caller{Token: "t"}, Request{Method: http.MethodGet, Path: "/v1/y"})
	if err != nil || res.OK() || res.Status != http.StatusNotFound {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
	for _, k := range []string{"Content-Type", "X-Forwarded-For", "X-Request-Id", "X-Atl-Admin-Mode"} {
		if got.Get(k) != "" {
			t.Errorf("unexpected header %s", k)
		}
	}
}

func TestDoErrors(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	if _, err := New(srv.URL, time.Second).Do(context.Background(), Caller{}, Request{Method: http.MethodGet, Path: "/"}); err == nil {
		t.Error("unreachable gateway must fail")
	}
	if _, err := New("http://x", time.Second).Do(context.Background(), Caller{}, Request{Method: "BAD METHOD", Path: "/"}); err == nil {
		t.Error("invalid request must fail")
	}
}
