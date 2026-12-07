package rpc

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"

	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/gen/authz/v1/authzv1connect"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/mfa"
)

type fakeMFA struct {
	err   error
	proof mfa.Proof
}

func (f *fakeMFA) Challenge(_ context.Context, userID string) (mfa.Challenge, error) {
	if userID == "none" {
		return mfa.Challenge{}, f.err
	}
	return mfa.Challenge{HasFactors: true, TOTP: true, WebAuthnID: "c1", WebAuthnOptions: []byte(`{"challenge":"x"}`)}, f.err
}

func (f *fakeMFA) Verify(_ context.Context, _ string, p mfa.Proof) error {
	f.proof = p
	return f.err
}

func TestStepUp(t *testing.T) {
	seed := make([]byte, ed25519.SeedSize)
	_, _ = rand.Read(seed)
	signer, _ := principal.NewSigner(base64.StdEncoding.EncodeToString(seed))
	verifier, _ := principal.NewVerifier(signer.PublicKey())
	m := &fakeMFA{}
	path, h := authzv1connect.NewAuthzServiceHandler(&Handler{Verifier: verifier, MFA: m})
	mux := http.NewServeMux()
	mux.Handle(path, h)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c := authzv1connect.NewAuthzServiceClient(srv.Client(), srv.URL)
	ctx := context.Background()
	sign := func(p principal.Principal) string { tok, _ := signer.Sign(p); return tok }
	gw := sign(principal.Principal{ID: StepUpIssuer, Kind: principal.KindService})

	res, err := c.StepUpChallenge(ctx, connect.NewRequest(&authzv1.StepUpChallengeRequest{PrincipalToken: gw, UserId: "u1"}))
	if err != nil || !res.Msg.GetHasFactors() || !res.Msg.GetTotp() || res.Msg.GetWebauthnChallengeId() != "c1" || res.Msg.GetWebauthnOptionsJson() != `{"challenge":"x"}` {
		t.Fatalf("challenge: %v %v", res, err)
	}
	for name, tok := range map[string]string{
		"user":          sign(principal.Principal{ID: "u1", Kind: principal.KindUser}),
		"other service": sign(principal.Principal{ID: "members", Kind: principal.KindService}),
	} {
		if _, err := c.StepUpChallenge(ctx, connect.NewRequest(&authzv1.StepUpChallengeRequest{PrincipalToken: tok, UserId: "u1"})); connect.CodeOf(err) != connect.CodePermissionDenied {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if _, err := c.StepUpVerify(ctx, connect.NewRequest(&authzv1.StepUpVerifyRequest{PrincipalToken: "bad", UserId: "u1"})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("bad token: %v", err)
	}
	if _, err := c.StepUpVerify(ctx, connect.NewRequest(&authzv1.StepUpVerifyRequest{PrincipalToken: gw})); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("missing user: %v", err)
	}

	verify := func() (*connect.Response[authzv1.StepUpVerifyResponse], error) {
		return c.StepUpVerify(ctx, connect.NewRequest(&authzv1.StepUpVerifyRequest{
			PrincipalToken: gw, UserId: "u1", Kind: "webauthn", ChallengeId: "c1", CredentialJson: "{}", Code: "123456",
		}))
	}
	if res, err := verify(); err != nil || !res.Msg.GetOk() || m.proof.Kind != "webauthn" || m.proof.ChallengeID != "c1" || string(m.proof.Credential) != "{}" || m.proof.Code != "123456" {
		t.Fatalf("verify: %v %v %+v", res, err, m.proof)
	}
	m.err = mfa.ErrInvalid
	if res, err := verify(); err != nil || res.Msg.GetOk() {
		t.Fatalf("invalid: %v %v", res, err)
	}
	for want, e := range map[connect.Code]error{
		connect.CodeResourceExhausted: mfa.ErrLocked, connect.CodeFailedPrecondition: mfa.ErrNotEnrolled,
		connect.CodeInvalidArgument: mfa.ErrKind, connect.CodeUnavailable: errors.New("down"),
	} {
		m.err = e
		if _, err := verify(); connect.CodeOf(err) != want {
			t.Fatalf("%v: %v", e, err)
		}
	}
	if _, err := c.StepUpChallenge(ctx, connect.NewRequest(&authzv1.StepUpChallengeRequest{PrincipalToken: gw, UserId: "u1"})); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("challenge down: %v", err)
	}
}
