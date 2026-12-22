package clients_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

func TestSignatures(t *testing.T) {
	up := testenv.NewUpstream(t)
	s := clients.NewSignatures(up.URL+"/", testenv.Signer(t))
	ctx := testkit.As(testenv.Member)
	in := clients.NewEnvelope{Owner: "atl:borrowing:paris:sheet/x", Kind: "borrowing_sheet", Document: []byte("%PDF-"),
		Signers: []clients.EnvelopeSigner{{Name: "Ada", Fields: []clients.EnvelopeField{{Type: "SIGNATURE", Page: 1}}}}}
	env, err := s.Create(ctx, in)
	if err != nil || env.Status != clients.EnvelopePending || env.Signers[0].Token == "" {
		t.Fatalf("create %+v %v", env, err)
	}
	asService(t, up, "signatures")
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
	if _, err := s.Get(ctx, "missing"); !errors.Is(err, svcclient.ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	up.Force("/internal", http.StatusUnprocessableEntity)
	if _, err := s.Create(ctx, in); status(err) != 502 {
		t.Fatalf("refused: %v", err)
	}
	up.Force("/internal", http.StatusTooManyRequests)
	if _, err := s.Get(ctx, env.ID); status(err) != 503 {
		t.Fatalf("throttled: %v", err)
	}
	for name, tc := range map[string]struct {
		client *clients.Signatures
		status int
		code   string
	}{
		"unconfigured": {clients.NewSignatures(up.URL, nil), 503, "signature_unavailable"},
		"unreachable":  {clients.NewSignatures("http://127.0.0.1:1", testenv.Signer(t)), 503, "signature_unavailable"},
		"invalid body": {clients.NewSignatures(answering(t, "{"), testenv.Signer(t)), 502, "bad_gateway"},
	} {
		if _, err := tc.client.Get(ctx, "x"); status(err) != tc.status || problem.From(err).Code != tc.code {
			t.Errorf("%s: %v", name, err)
		}
	}
}
