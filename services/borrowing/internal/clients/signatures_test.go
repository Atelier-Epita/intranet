package clients_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

func TestSignatures(t *testing.T) {
	up := testenv.NewUpstream(t)
	s := &clients.Signatures{BaseURL: up.Server.URL + "/", HTTP: clients.NewHTTP(5 * time.Second), Signer: testenv.Signer(t)}
	ctx := testenv.As(testenv.Member)
	in := clients.NewEnvelope{Owner: "atl:borrowing:paris:sheet/x", Kind: "borrowing_sheet", Document: []byte("%PDF-"),
		Signers: []clients.EnvelopeSigner{{Name: "Ada", Fields: []clients.EnvelopeField{{Type: "SIGNATURE", Page: 1}}}}}
	env, err := s.Create(ctx, in)
	if err != nil || env.Status != clients.EnvelopePending || env.Signers[0].Token == "" {
		t.Fatalf("create %+v %v", env, err)
	}
	v, _ := principal.NewVerifier(testenv.Signer(t).PublicKey())
	if p, err := v.Verify(up.Token("signatures")); err != nil || p.Kind != principal.KindService || p.ID != "borrowing" {
		t.Fatalf("service principal %+v %v", p, err)
	}
	if got, err := s.Get(ctx, env.ID); err != nil || got.ID != env.ID {
		t.Fatalf("get %v", err)
	}
	if got, err := s.Sync(ctx, env.ID); err != nil || got.ID != env.ID {
		t.Fatalf("sync %v", err)
	}
	if got, err := s.Cancel(ctx, env.ID); err != nil || got.Status != clients.EnvelopeCancelled {
		t.Fatalf("cancel %v", err)
	}
	if _, err := s.Cancel(ctx, env.ID); problem.From(err).Code != "envelope_closed" || status(err) != 409 {
		t.Fatalf("cancel closed: %v", err)
	}
	if _, err := s.Get(ctx, "missing"); !errors.Is(err, clients.ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	if _, err := s.Create(ctx, clients.NewEnvelope{}); status(err) != 502 {
		t.Fatalf("refused: %v", err)
	}
	up.Force("/internal", http.StatusTooManyRequests)
	if _, err := s.Get(ctx, env.ID); status(err) != 503 {
		t.Fatalf("throttled: %v", err)
	}
	if _, err := (&clients.Signatures{BaseURL: up.Server.URL}).Get(ctx, "x"); problem.From(err).Code != "signature_unavailable" {
		t.Fatalf("unconfigured: %v", err)
	}
	if _, err := (&clients.Signatures{BaseURL: "://bad", Signer: testenv.Signer(t)}).Get(ctx, "x"); status(err) != 500 {
		t.Fatalf("invalid URL: %v", err)
	}
	if _, err := (&clients.Signatures{BaseURL: "http://127.0.0.1:1", HTTP: http.DefaultClient, Signer: testenv.Signer(t)}).Get(ctx, "x"); status(err) != 503 {
		t.Fatalf("unreachable: %v", err)
	}
	garbage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("{")) }))
	defer garbage.Close()
	if _, err := (&clients.Signatures{BaseURL: garbage.URL, HTTP: http.DefaultClient, Signer: testenv.Signer(t)}).Get(ctx, "x"); status(err) != 502 {
		t.Fatalf("invalid body: %v", err)
	}
}
