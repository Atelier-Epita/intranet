package svcclient

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

func serve(t *testing.T, status int, answer string) (string, *http.Request, *string) {
	t.Helper()
	req, body := new(http.Request), new(string)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		*req, *body = *r, string(b)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, answer)
	}))
	t.Cleanup(s.Close)
	return s.URL, req, body
}

func user() context.Context {
	return principal.WithToken(principal.WithContext(context.Background(),
		principal.Principal{ID: "u", Kind: principal.KindUser, RequestID: "rid"}), "user-token")
}

func TestCall(t *testing.T) {
	url, req, body := serve(t, http.StatusCreated, `{"n":2}`)
	c := New("things", url+"/", Caller)
	var out struct{ N int }
	if err := c.Call(user(), http.MethodPost, "/v1/things?a=b", map[string]int{"n": 1}, &out); err != nil || out.N != 2 {
		t.Fatalf("answer %+v %v", out, err)
	}
	if req.Method != http.MethodPost || req.RequestURI != "/v1/things?a=b" || *body != `{"n":1}` ||
		req.Header.Get("Content-Type") != "application/json" || req.Header.Get("X-Request-Id") != "rid" ||
		req.Header.Get(principal.Header) != "user-token" {
		t.Fatalf("request %+v %s", req, *body)
	}
	var raw []byte
	if err := c.Call(context.Background(), http.MethodGet, "/", nil, &raw); err != nil || string(raw) != `{"n":2}` {
		t.Fatalf("raw %s %v", raw, err)
	}
	if _, sent := req.Header[http.CanonicalHeaderKey(principal.Header)]; sent {
		t.Fatal("empty token sent")
	}
	c.MaxBody = 3
	if err := c.Call(user(), http.MethodGet, "/", nil, &out); problem.From(err).Status != http.StatusBadGateway {
		t.Fatalf("oversized answer: %v", err)
	}
}

func TestServiceToken(t *testing.T) {
	signer, err := principal.NewSigner(base64.StdEncoding.EncodeToString(make([]byte, ed25519.SeedSize)))
	if err != nil {
		t.Fatal(err)
	}
	verifier, err := principal.NewVerifier(signer.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	url, req, _ := serve(t, http.StatusNoContent, "")
	if err := New("things", url, Service(signer, "caller")).Call(user(), http.MethodDelete, "/", nil, nil); err != nil {
		t.Fatal(err)
	}
	p, err := verifier.Verify(req.Header.Get(principal.Header))
	if err != nil || p != (principal.Principal{ID: "caller", Kind: principal.KindService, RequestID: "rid"}) {
		t.Fatalf("principal %+v %v", p, err)
	}
}

func TestErrors(t *testing.T) {
	for _, tc := range []struct {
		status, problem, cause int
		is                     error
	}{
		{status: http.StatusNotFound, is: ErrNotFound},
		{status: http.StatusUnauthorized, is: ErrForbidden},
		{status: http.StatusForbidden, is: ErrForbidden},
		{status: http.StatusConflict, problem: http.StatusBadGateway, cause: http.StatusConflict},
		{status: http.StatusTooManyRequests, problem: http.StatusServiceUnavailable, cause: http.StatusTooManyRequests},
		{status: http.StatusInternalServerError, problem: http.StatusServiceUnavailable, cause: http.StatusInternalServerError},
	} {
		url, _, _ := serve(t, tc.status, "{}")
		err := New("things", url, Caller).Call(user(), http.MethodGet, "/", nil, nil)
		if tc.is != nil && !errors.Is(err, tc.is) || Status(err) != tc.cause || tc.is == nil && problem.From(err).Status != tc.problem {
			t.Errorf("status %d: %v", tc.status, err)
		}
	}

	url, _, _ := serve(t, http.StatusOK, "not json")
	noToken := func(context.Context) (string, error) { return "", errors.New("no key") }
	var out struct{}
	for name, tc := range map[string]struct {
		c      *Client
		in     any
		status int
	}{
		"invalid answer": {New("things", url, Caller), nil, http.StatusBadGateway},
		"down":           {New("things", "http://127.0.0.1:1", Caller), nil, http.StatusServiceUnavailable},
		"no token":       {New("things", url, noToken), nil, http.StatusInternalServerError},
		"invalid body":   {New("things", url, Caller), make(chan int), http.StatusInternalServerError},
		"invalid URL":    {New("things", "http://\x00", Caller), nil, http.StatusInternalServerError},
	} {
		err := tc.c.Call(user(), http.MethodPost, "/", tc.in, &out)
		if p := problem.From(err); p.Status != tc.status || strings.Contains(p.Detail, "127.0.0.1") {
			t.Errorf("%s: %+v", name, p)
		}
	}
}
