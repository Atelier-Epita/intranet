package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/signatures/internal/envelope"
)

const secret = "0123456789abcdef0123456789"

type fakeEnvelopes struct {
	mu      sync.Mutex
	synced  chan string
	actor   string
	getErr  error
	syncErr error
}

func (f *fakeEnvelopes) Create(_ context.Context, in envelope.CreateInput) (envelope.Envelope, error) {
	if in.Kind == "" {
		return envelope.Envelope{}, problem.Validation(map[string]string{"kind": "invalid"})
	}
	return envelope.Envelope{ID: "e1", Status: envelope.StatusPending}, nil
}

func (f *fakeEnvelopes) Get(context.Context, string) (envelope.Envelope, error) {
	return envelope.Envelope{ID: "e1"}, f.getErr
}

func (f *fakeEnvelopes) Cancel(context.Context, string) (envelope.Envelope, error) {
	return envelope.Envelope{ID: "e1", Status: envelope.StatusCancelled}, nil
}

func (f *fakeEnvelopes) Sync(context.Context, string) error { return f.syncErr }

func (f *fakeEnvelopes) SyncProvider(ctx context.Context, id string) error {
	f.mu.Lock()
	f.actor = principal.FromContext(ctx).ID
	f.mu.Unlock()
	f.synced <- id
	return f.syncErr
}

func router(f *fakeEnvelopes, p *principal.Principal) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	if p != nil {
		r.Use(func(c *gin.Context) {
			c.Request = c.Request.WithContext(principal.WithContext(c.Request.Context(), *p))
		})
	}
	(&Handler{Envelopes: f, WebhookSecret: secret, MaxBytes: 1 << 20, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}).Register(r)
	return r
}

func call(r http.Handler, method, path string, body []byte, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestInternalRoutes(t *testing.T) {
	f := &fakeEnvelopes{synced: make(chan string, 1)}
	svc := &principal.Principal{ID: "borrowing", Kind: principal.KindService}
	r := router(f, svc)
	body, _ := json.Marshal(envelope.CreateInput{Kind: "k"})
	if w := call(r, http.MethodPost, "/internal/v1/envelopes", body, nil); w.Code != http.StatusCreated || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("create %d", w.Code)
	}
	if w := call(r, http.MethodPost, "/internal/v1/envelopes", []byte(`{}`), nil); w.Code != http.StatusUnprocessableEntity && w.Code != http.StatusBadRequest {
		t.Fatalf("invalid create %d", w.Code)
	}
	for _, p := range []string{"/internal/v1/envelopes/e1/cancel", "/internal/v1/envelopes/e1/sync"} {
		if w := call(r, http.MethodPost, p, nil, nil); w.Code != http.StatusOK {
			t.Fatalf("%s %d", p, w.Code)
		}
	}
	if w := call(r, http.MethodGet, "/internal/v1/envelopes/e1", nil, nil); w.Code != http.StatusOK {
		t.Fatalf("get %d", w.Code)
	}
	f.syncErr = problem.Unavailable("down")
	if w := call(r, http.MethodPost, "/internal/v1/envelopes/e1/sync", nil, nil); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("sync error %d", w.Code)
	}
	f.getErr = problem.NotFound("envelope_not_found", "x")
	if w := call(r, http.MethodPost, "/internal/v1/envelopes/e1/sync", nil, nil); w.Code != http.StatusNotFound {
		t.Fatalf("sync missing %d", w.Code)
	}
}

func TestInternalRoutesNeedService(t *testing.T) {
	f := &fakeEnvelopes{}
	for _, p := range []*principal.Principal{nil, {ID: "u1", Kind: principal.KindUser}} {
		if w := call(router(f, p), http.MethodGet, "/internal/v1/envelopes/e1", nil, nil); w.Code != http.StatusForbidden {
			t.Fatalf("principal %+v: %d", p, w.Code)
		}
	}
}

func TestWebhook(t *testing.T) {
	f := &fakeEnvelopes{synced: make(chan string, 1)}
	r := router(f, nil)
	body := []byte(`{"event":"DOCUMENT_COMPLETED","payload":{"envelopeId":"envelope_9","status":"COMPLETED"}}`)
	if w := call(r, http.MethodPost, WebhookPath, body, map[string]string{"X-Documenso-Secret": "wrong"}); w.Code != http.StatusUnauthorized {
		t.Fatalf("bad secret %d", w.Code)
	}
	if w := call(r, http.MethodPost, WebhookPath, []byte("{"), map[string]string{"X-Documenso-Secret": secret}); w.Code != http.StatusBadRequest {
		t.Fatalf("bad body %d", w.Code)
	}
	if w := call(r, http.MethodPost, WebhookPath, body, map[string]string{"X-Documenso-Secret": secret}); w.Code != http.StatusAccepted {
		t.Fatalf("webhook %d", w.Code)
	}
	select {
	case id := <-f.synced:
		if id != "envelope_9" {
			t.Fatalf("synced %q", id)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no background sync")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.actor != "signatures" {
		t.Fatalf("actor %q", f.actor)
	}
}

func TestWebhookSaturated(t *testing.T) {
	f := &fakeEnvelopes{synced: make(chan string)}
	h := &Handler{Envelopes: f, WebhookSecret: secret, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h.Register(r)
	for range maxInflight {
		h.inflight <- struct{}{}
	}
	if w := call(r, http.MethodPost, WebhookPath, []byte(`{}`), map[string]string{"X-Documenso-Secret": secret}); w.Code != http.StatusAccepted {
		t.Fatalf("saturated %d", w.Code)
	}
}
