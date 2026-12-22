package api

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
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

func handler(f *fakeEnvelopes) *Handler {
	return &Handler{Envelopes: f, WebhookSecret: secret, MaxBytes: 1 << 20, Log: testkit.Logger()}
}

// router serves f to callers with the principal p.
func router(t *testing.T, f *fakeEnvelopes, p principal.Principal) *testkit.API {
	x := testkit.NewAPI(t, handler(f).Register)
	x.User = func(string) principal.Principal { return p }
	return x
}

func TestInternalRoutes(t *testing.T) {
	f := &fakeEnvelopes{synced: make(chan string, 1)}
	x := router(t, f, principal.Principal{ID: "borrowing", Kind: principal.KindService})
	w := x.Call(http.MethodPost, "/internal/v1/envelopes", "", envelope.CreateInput{Kind: "k"})
	x.Expect(w, http.StatusCreated, nil)
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("signing tokens may be cached")
	}
	x.Expect(x.Call(http.MethodPost, "/internal/v1/envelopes", "", map[string]any{}), http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodPost, "/internal/v1/envelopes/e1/cancel", "", nil), http.StatusOK, nil)
	x.Expect(x.Call(http.MethodGet, "/internal/v1/envelopes/e1", "", nil), http.StatusOK, nil)
	sync := func(status int) {
		t.Helper()
		x.Expect(x.Call(http.MethodPost, "/internal/v1/envelopes/e1/sync", "", nil), status, nil)
	}
	sync(http.StatusOK)
	f.syncErr = problem.Unavailable("down")
	sync(http.StatusServiceUnavailable)
	f.getErr = problem.NotFound("envelope_not_found", "x")
	sync(http.StatusNotFound)
}

func TestInternalRoutesNeedService(t *testing.T) {
	for _, p := range []principal.Principal{principal.Anonymous("", ""), {ID: "u1", Kind: principal.KindUser}} {
		x := router(t, &fakeEnvelopes{}, p)
		x.Expect(x.Call(http.MethodGet, "/internal/v1/envelopes/e1", "", nil), http.StatusForbidden, nil)
	}
}

func TestWebhook(t *testing.T) {
	f := &fakeEnvelopes{synced: make(chan string, 1)}
	x := router(t, f, principal.Anonymous("", ""))
	post := func(secret, body string, status int) {
		t.Helper()
		x.Expect(x.Call(http.MethodPost, WebhookPath, "", strings.NewReader(body), "X-Documenso-Secret", secret), status, nil)
	}
	body := `{"event":"DOCUMENT_COMPLETED","payload":{"envelopeId":"envelope_9","status":"COMPLETED"}}`
	post("wrong", body, http.StatusUnauthorized)
	post(secret, "{", http.StatusBadRequest)
	post(secret, strings.Repeat(" ", maxWebhookBody+1), http.StatusBadRequest)
	post(secret, body, http.StatusAccepted)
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

// Webhooks beyond maxInflight are acknowledged without a sync: the reconciliation job catches up.
func TestWebhookSaturated(t *testing.T) {
	f := &fakeEnvelopes{synced: make(chan string, 1)}
	h := handler(f)
	x := testkit.NewAPI(t, h.Register)
	for range maxInflight {
		h.inflight <- struct{}{}
	}
	x.Expect(x.Call(http.MethodPost, WebhookPath, "", map[string]any{}, "X-Documenso-Secret", secret), http.StatusAccepted, nil)
	if len(h.inflight) != maxInflight {
		t.Fatal("sync started beyond the limit")
	}
}
