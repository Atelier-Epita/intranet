package provider

import (
	"context"
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestParseCents(t *testing.T) {
	ok := map[string]int64{"12.34": 1234, "-12.3": -1230, "4": 400, "0.05": 5, "+1.500": 150, ".5": 50, "-0": 0}
	for in, want := range ok {
		if got, err := ParseCents(in); err != nil || got != want {
			t.Errorf("%q: %d %v", in, got, err)
		}
	}
	for _, in := range []string{"", "-", "1.234", "abc", "1,5", "99999999999999999999"} {
		if _, err := ParseCents(in); err == nil {
			t.Errorf("%q accepted", in)
		}
	}
}

func TestHelpers(t *testing.T) {
	if MaskIBAN("fr76 3000 2005 5000 0015 7845 Z02") != "•••• 5Z02" || MaskIBAN("123") != "" {
		t.Fatal("mask")
	}
	d := Day(time.Date(2026, 3, 4, 23, 30, 0, 0, time.FixedZone("x", 3600)))
	if d.Format(time.RFC3339) != "2026-03-04T00:00:00Z" {
		t.Fatal(d)
	}
	r := NewRegistry(stub("b"), stub("a"))
	if p, ok := r.Get("a"); !ok || p.Name() != "a" || len(r.Names()) != 2 || r.Names()[0] != "a" {
		t.Fatal("registry")
	}
	if _, ok := r.Get("z"); ok {
		t.Fatal("unknown provider")
	}
}

type stub string

func (s stub) Name() string                                    { return string(s) }
func (stub) Start(context.Context, Start) (Started, error)     { return Started{}, nil }
func (stub) Complete(context.Context, string) (Session, error) { return Session{}, nil }
func (stub) Accounts(context.Context, Session) ([]Account, error) {
	return nil, nil
}
func (stub) Transactions(context.Context, Session, string, time.Time, time.Time) ([]Transaction, error) {
	return nil, nil
}
func (stub) Revoke(context.Context, Session) error { return nil }

func TestKeys(t *testing.T) {
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	pkcs1 := string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)}))
	der, _ := x509.MarshalPKCS8PrivateKey(k)
	pkcs8 := base64.StdEncoding.EncodeToString(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
	for _, s := range []string{pkcs1, pkcs8} {
		got, err := ParseRSAPrivateKey(s)
		if err != nil || !got.Equal(k) {
			t.Fatalf("parse: %v", err)
		}
	}
	edDER, _ := x509.MarshalPKCS8PrivateKey(ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize)))
	if _, err := ParseRSAPrivateKey(string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: edDER}))); err == nil ||
		!strings.Contains(err.Error(), "not RSA") {
		t.Fatalf("ed25519 key: %v", err)
	}
	if _, err := SignRS256(&rsa.PrivateKey{}, []byte("data")); err == nil {
		t.Fatal("unusable key signed")
	}
	notPEM := base64.StdEncoding.EncodeToString([]byte("nope"))
	badDER := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte("x")}))
	for _, s := range []string{"!!!", notPEM, badDER} {
		if _, err := ParseRSAPrivateKey(s); err == nil {
			t.Fatalf("%q accepted", s)
		}
	}
	sig, err := SignRS256(k, []byte("data"))
	sum := sha256.Sum256([]byte("data"))
	if err != nil || rsa.VerifyPKCS1v15(&k.PublicKey, crypto.SHA256, sum[:], sig) != nil {
		t.Fatal("signature")
	}
}

func testClient() *Client {
	c := NewClient("test", time.Second)
	c.Sleep = func(context.Context, time.Duration) error { return nil }
	return c
}

func TestClientRetries(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch n := calls.Add(1); {
		case r.URL.Path == "/bad":
			w.WriteHeader(http.StatusBadRequest)
		case r.URL.Path == "/down":
			w.WriteHeader(http.StatusBadGateway)
		case r.URL.Path == "/garbage":
			_, _ = w.Write([]byte("{"))
		case n == 1:
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
		default:
			if r.Header.Get("Content-Type") != "application/json" || r.Header.Get("X-A") != "b" {
				w.WriteHeader(http.StatusTeapot)
				return
			}
			_, _ = w.Write([]byte(`{"ok":true}`))
		}
	}))
	defer srv.Close()
	c := testClient()
	var waits []time.Duration
	c.Sleep = func(_ context.Context, d time.Duration) error { waits = append(waits, d); return nil }
	var out struct{ OK bool }
	err := c.Do(context.Background(), Request{Method: http.MethodPost, URL: srv.URL + "/ok", Body: map[string]int{"a": 1},
		Header: http.Header{"X-A": {"b"}}}, &out)
	if err != nil || !out.OK || calls.Load() != 2 || waits[0] != time.Second {
		t.Fatalf("retry: %v %v %d %v", err, out, calls.Load(), waits)
	}
	calls.Store(0)
	if err := c.Do(context.Background(), Request{Method: http.MethodGet, URL: srv.URL + "/bad"}, nil); HTTPStatus(err) != 400 || calls.Load() != 1 {
		t.Fatalf("no retry on 400: %v", err)
	}
	calls.Store(0)
	err = c.Do(context.Background(), Request{Method: http.MethodGet, URL: srv.URL + "/down"}, nil)
	if HTTPStatus(err) != 502 || calls.Load() != 4 || err.Error() != "provider test: status 502" {
		t.Fatalf("exhausted: %v %d", err, calls.Load())
	}
	if err := c.Do(context.Background(), Request{Method: http.MethodGet, URL: srv.URL + "/garbage"}, &out); err == nil {
		t.Fatal("decode")
	}
	if err := c.Do(context.Background(), Request{Method: http.MethodGet, URL: srv.URL + "/ok"}, nil); err == nil {
		t.Fatal("teapot")
	}
	if err := c.Do(context.Background(), Request{Method: http.MethodGet, URL: "http://127.0.0.1:1/x"}, nil); err == nil || HTTPStatus(err) != 0 {
		t.Fatal("network")
	}
	if err := c.Do(context.Background(), Request{Method: "BAD METHOD", URL: srv.URL}, nil); err == nil {
		t.Fatal("bad request")
	}
	if err := c.Do(context.Background(), Request{Method: http.MethodPost, URL: srv.URL, Body: func() {}}, nil); err == nil {
		t.Fatal("encode")
	}
	c.Sleep = func(context.Context, time.Duration) error { return errors.New("cancelled") }
	if err := c.Do(context.Background(), Request{Method: http.MethodGet, URL: srv.URL + "/down"}, nil); err == nil {
		t.Fatal("cancel")
	}
}

func TestClientBodies(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/truncated" {
			w.Header().Set("Content-Length", "10")
			_, _ = w.Write([]byte("{"))
			w.(http.Flusher).Flush()
			panic(http.ErrAbortHandler)
		}
	}))
	defer srv.Close()
	c := testClient()
	c.Retries = 0
	var out struct{ OK bool }
	if err := c.Do(context.Background(), Request{Method: http.MethodGet, URL: srv.URL + "/empty"}, &out); err != nil || out.OK {
		t.Fatalf("empty answer: %v %v", err, out)
	}
	err := c.Do(context.Background(), Request{Method: http.MethodGet, URL: srv.URL + "/truncated"}, &out)
	if err == nil || !strings.Contains(err.Error(), "read answer") {
		t.Fatalf("truncated answer: %v", err)
	}
}

func TestSleep(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	if sleep(ctx, time.Millisecond) != nil {
		t.Fatal("sleep")
	}
	cancel()
	if sleep(ctx, time.Hour) == nil {
		t.Fatal("cancelled sleep")
	}
}
