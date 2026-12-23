package signing_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/pkg/signing/signingtest"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
)

func answering(t *testing.T, status int, body string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Atl-Principal") == "" {
			t.Error("call without the service identity")
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestClient(t *testing.T) {
	up := signingtest.New(t)
	c := signing.New(up.URL+"/", "finance", signingtest.Signer(t))
	ctx := testkit.As("u1")
	env, err := c.Create(ctx, signing.NewEnvelope{Owner: "atl:finance:paris:quote/x", Signers: []signing.Signer{{Name: "Ada"}, {Name: "Bob"}}})
	if err != nil || env.Status != signing.StatusPending {
		t.Fatalf("create %+v %v", env, err)
	}
	s0, err0 := env.Session(0)
	s1, err1 := env.Session(1)
	if err0 != nil || err1 != nil || s0.Token == s1.Token || !strings.HasPrefix(s0.QR, "data:image/png;base64,") {
		t.Fatalf("sessions %v %v", err0, err1)
	}
	if _, err := env.Session(2); problem.From(err).Code != "signature_closed" {
		t.Fatalf("unknown signer: %v", err)
	}
	if got, err := c.Get(ctx, env.ID); err != nil || got.ID != env.ID {
		t.Fatalf("get %v", err)
	}
	if err := c.Drop(ctx, env.ID); err != nil || up.Get(env.ID).Status != signing.StatusCancelled {
		t.Fatalf("drop %v", err)
	}
	if _, err := c.Cancel(ctx, env.ID); problem.From(err).Code != "envelope_closed" {
		t.Fatalf("cancel closed: %v", err)
	}
	if err := errors.Join(c.Drop(ctx, env.ID), c.Drop(ctx, "missing")); err != nil {
		t.Fatalf("drop closed or missing: %v", err)
	}
	if _, err := c.Get(ctx, "missing"); !errors.Is(err, svcclient.ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	if got, err := c.Refresh(ctx, "missing", "o"); err != nil || got.Status != signing.StatusCancelled || got.Owner != "o" {
		t.Fatalf("refresh missing: %+v %v", got, err)
	}
	up.SetDown(true)
	if err := c.Drop(ctx, env.ID); problem.From(err).Code != "signature_unavailable" {
		t.Fatalf("drop while down: %v", err)
	}
}

func TestClientFailures(t *testing.T) {
	signer := signingtest.Signer(t)
	for name, tc := range map[string]struct {
		client *signing.Client
		status int
		code   string
	}{
		"unconfigured": {signing.New("http://x", "finance", nil), 503, "signature_unavailable"},
		"unreachable":  {signing.New("http://127.0.0.1:1", "finance", signer), 503, "signature_unavailable"},
		"throttled":    {signing.New(answering(t, 429, ""), "finance", signer), 503, "signature_unavailable"},
		"refused":      {signing.New(answering(t, 422, "{}"), "finance", signer), 502, "bad_gateway"},
		"invalid body": {signing.New(answering(t, 200, "{"), "finance", signer), 502, "bad_gateway"},
	} {
		if _, err := tc.client.Get(t.Context(), "x"); problem.From(err).Status != tc.status || problem.From(err).Code != tc.code {
			t.Errorf("%s: %v", name, err)
		}
	}
}
