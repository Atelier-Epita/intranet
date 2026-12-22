package mfa_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"

	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/authz/internal/mfa"
	"github.com/Atelier-Epita/intranet/services/authz/internal/mfa/mfatest"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/testenv"
)

func code(t *testing.T, secret string, at time.Time) string {
	t.Helper()
	c, err := totp.GenerateCodeCustom(secret, at, totp.ValidateOpts{Period: 30, Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func status(err error) int { return problem.From(err).Status }

// enrollTOTP creates and confirms a TOTP factor and returns its secret.
func enrollTOTP(t *testing.T, s *mfa.Service, user string) (model.Factor, string) {
	t.Helper()
	ctx := testenv.As(user, principal.KindUser)
	n, err := s.CreateTOTP(ctx, user, " Phone ")
	if err != nil || n.Factor.Name != "Phone" || n.Secret == "" {
		t.Fatalf("create: %v %+v", err, n)
	}
	f, err := s.ConfirmTOTP(ctx, user, n.Factor.ID, code(t, n.Secret, time.Now()))
	if err != nil || f.Pending {
		t.Fatalf("confirm: %v", err)
	}
	return f, n.Secret
}

func TestTOTP(t *testing.T) {
	e := testenv.New(t, "")
	s, ctx := e.MFA, testenv.As("u1", principal.KindUser)
	n, err := s.CreateTOTP(ctx, "u1", "Phone")
	if err != nil {
		t.Fatal(err)
	}
	if fs, _ := s.List(ctx, "u1", "", 10); len(fs) != 0 {
		t.Fatal("pending factor listed")
	}
	if raw, _, _ := e.Store.Factor(ctx, "u1", n.Factor.ID); raw.Secret == n.Secret || raw.Secret == "" {
		t.Fatal("secret must be sealed")
	}
	if _, err := s.ConfirmTOTP(ctx, "u1", n.Factor.ID, "000000"); status(err) != 422 {
		t.Fatalf("wrong code: %v", err)
	}
	if _, err := s.ConfirmTOTP(ctx, "u2", n.Factor.ID, code(t, n.Secret, time.Now())); status(err) != 404 {
		t.Fatalf("other user: %v", err)
	}
	now := time.Now()
	if _, err := s.ConfirmTOTP(ctx, "u1", n.Factor.ID, code(t, n.Secret, now)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConfirmTOTP(ctx, "u1", n.Factor.ID, code(t, n.Secret, now)); status(err) != 409 {
		t.Fatalf("confirm twice: %v", err)
	}
	if err := s.Verify(ctx, "u1", mfa.Proof{Kind: model.FactorTOTP, Code: code(t, n.Secret, now)}); !errors.Is(err, mfa.ErrInvalid) {
		t.Fatalf("confirmation code replayed: %v", err)
	}
	next := code(t, n.Secret, now.Add(30*time.Second))
	if err := s.Verify(ctx, "u1", mfa.Proof{Kind: model.FactorTOTP, Code: next}); err != nil {
		t.Fatalf("verify: %v", err)
	}
	if err := s.Verify(ctx, "u1", mfa.Proof{Kind: model.FactorTOTP, Code: next}); !errors.Is(err, mfa.ErrInvalid) {
		t.Fatalf("replay: %v", err)
	}
	if fs, _ := s.List(ctx, "u1", "", 10); len(fs) != 1 || fs[0].LastUsedAt == nil {
		t.Fatalf("list: %+v", fs)
	}
	if _, err := s.CreateTOTP(ctx, "u1", "  "); status(err) != 422 {
		t.Fatalf("blank name: %v", err)
	}
	if err := s.Verify(ctx, "u1", mfa.Proof{Kind: "sms"}); !errors.Is(err, mfa.ErrKind) {
		t.Fatalf("kind: %v", err)
	}
	if err := s.Verify(ctx, "nobody", mfa.Proof{Kind: model.FactorTOTP, Code: next}); !errors.Is(err, mfa.ErrNotEnrolled) {
		t.Fatalf("not enrolled: %v", err)
	}
}

func TestLockout(t *testing.T) {
	e := testenv.New(t, "")
	s, ctx := e.MFA, testenv.As("u1", principal.KindUser)
	_, secret := enrollTOTP(t, s, "u1")
	for i := range mfa.MaxFailures {
		if err := s.Verify(ctx, "u1", mfa.Proof{Kind: model.FactorTOTP, Code: "12345x"}); !errors.Is(err, mfa.ErrInvalid) {
			t.Fatalf("failure %d: %v", i, err)
		}
	}
	good := code(t, secret, time.Now().Add(30*time.Second))
	if err := s.Verify(ctx, "u1", mfa.Proof{Kind: model.FactorTOTP, Code: good}); !errors.Is(err, mfa.ErrLocked) {
		t.Fatalf("locked user verified: %v", err)
	}
	if n, _ := e.Store.CountMFAFailures(ctx, "u1", time.Now()); n != mfa.MaxFailures {
		t.Fatalf("locked attempts must not count: %d", n)
	}
}

// TestLockoutUnderParallelAttempts guesses codes concurrently: at most MaxFailures may be evaluated.
func TestLockoutUnderParallelAttempts(t *testing.T) {
	e := testenv.New(t, "")
	s, ctx := e.MFA, testenv.As("u1", principal.KindUser)
	enrollTOTP(t, s, "u1")
	const attempts = 40
	errs := make(chan error, attempts)
	for range attempts {
		go func() { errs <- s.Verify(ctx, "u1", mfa.Proof{Kind: model.FactorTOTP, Code: "12345x"}) }()
	}
	evaluated := 0
	for range attempts {
		switch err := <-errs; {
		case errors.Is(err, mfa.ErrInvalid):
			evaluated++
		case !errors.Is(err, mfa.ErrLocked):
			t.Error(err)
		}
	}
	if evaluated > mfa.MaxFailures {
		t.Fatalf("%d codes evaluated, limit %d", evaluated, mfa.MaxFailures)
	}
}

// TestSuccessResetsFailures checks that a valid code forgets the failures, and that attempts which
// cannot be evaluated are not counted.
func TestSuccessResetsFailures(t *testing.T) {
	e := testenv.New(t, "")
	s, ctx := e.MFA, testenv.As("u1", principal.KindUser)
	_, secret := enrollTOTP(t, s, "u1")
	for range mfa.MaxFailures - 1 {
		_ = s.Verify(ctx, "u1", mfa.Proof{Kind: model.FactorTOTP, Code: "12345x"})
	}
	if err := s.Verify(ctx, "u1", mfa.Proof{Kind: "sms"}); !errors.Is(err, mfa.ErrKind) {
		t.Fatalf("kind: %v", err)
	}
	if n, _ := e.Store.CountMFAFailures(ctx, "u1", time.Now()); n != mfa.MaxFailures-1 {
		t.Fatalf("failures: %d", n)
	}
	if err := s.Verify(ctx, "u1", mfa.Proof{Kind: model.FactorTOTP, Code: code(t, secret, time.Now().Add(30*time.Second))}); err != nil {
		t.Fatalf("last allowed attempt: %v", err)
	}
	if n, _ := e.Store.CountMFAFailures(ctx, "u1", time.Now()); n != 0 {
		t.Fatalf("failures after a success: %d", n)
	}
}

func TestWebAuthn(t *testing.T) {
	e := testenv.New(t, "")
	s, ctx := e.MFA, testenv.As("u1", principal.KindUser)
	key := mfatest.New(testenv.RPID, testenv.Origin)
	id, opts, err := s.BeginWebAuthn(ctx, "u1", "YubiKey")
	if err != nil || opts.AuthenticatorSelection.ResidentKey != "preferred" || opts.RelyingParty.ID != testenv.RPID {
		t.Fatalf("begin: %v %+v", err, opts)
	}
	raw, _ := json.Marshal(opts)
	reg := key.Register(mfatest.Challenge(raw))
	if _, err := s.FinishWebAuthn(ctx, "u2", id, reg); status(err) != 404 {
		t.Fatalf("ceremony of another user: %v", err)
	}
	f, err := s.FinishWebAuthn(ctx, "u1", id, reg)
	if err != nil || f.Kind != model.FactorWebAuthn || f.Name != "YubiKey" {
		t.Fatalf("finish: %v %+v", err, f)
	}
	if _, err := s.FinishWebAuthn(ctx, "u1", id, reg); status(err) != 404 {
		t.Fatalf("ceremony reused: %v", err)
	}
	id, opts, _ = s.BeginWebAuthn(ctx, "u1", "Again")
	if len(opts.CredentialExcludeList) != 1 {
		t.Fatal("registered keys must be excluded")
	}
	raw, _ = json.Marshal(opts)
	if _, err := s.FinishWebAuthn(ctx, "u1", id, key.Register(mfatest.Challenge(raw))); status(err) != 409 {
		t.Fatalf("duplicate key: %v", err)
	}
	if _, err := s.FinishWebAuthn(ctx, "u1", "missing", []byte("{}")); status(err) != 404 {
		t.Fatalf("unknown ceremony: %v", err)
	}
	id, opts, _ = s.BeginWebAuthn(ctx, "u1", "Bad")
	if _, err := s.FinishWebAuthn(ctx, "u1", id, []byte(`{"id":"x"}`)); status(err) != 422 {
		t.Fatalf("invalid response: %v", err)
	}

	c, err := s.Challenge(ctx, "u1")
	if err != nil || !c.HasFactors || c.TOTP || c.WebAuthnID == "" {
		t.Fatalf("challenge: %v %+v", err, c)
	}
	assertion := key.Assert(mfatest.Challenge(c.WebAuthnOptions))
	if err := s.Verify(ctx, "u1", mfa.Proof{Kind: model.FactorWebAuthn, ChallengeID: c.WebAuthnID, Credential: assertion}); err != nil {
		t.Fatalf("assertion: %v", err)
	}
	if err := s.Verify(ctx, "u1", mfa.Proof{Kind: model.FactorWebAuthn, ChallengeID: c.WebAuthnID, Credential: assertion}); !errors.Is(err, mfa.ErrInvalid) {
		t.Fatalf("assertion replayed: %v", err)
	}
	c, _ = s.Challenge(ctx, "u1")
	other := mfatest.New(testenv.RPID, testenv.Origin)
	other.ID = key.ID
	if err := s.Verify(ctx, "u1", mfa.Proof{Kind: model.FactorWebAuthn, ChallengeID: c.WebAuthnID, Credential: other.Assert(mfatest.Challenge(c.WebAuthnOptions))}); !errors.Is(err, mfa.ErrInvalid) {
		t.Fatalf("forged signature: %v", err)
	}
	if c, _ := s.Challenge(ctx, "nobody"); c.HasFactors {
		t.Fatal("factors of nobody")
	}
}

func TestDeleteAndErase(t *testing.T) {
	e := testenv.New(t, "")
	s, ctx := e.MFA, testenv.As("u1", principal.KindUser)
	f, _ := enrollTOTP(t, s, "u1")
	enrollTOTP(t, s, "u1")
	if err := s.Delete(ctx, "u2", f.ID); status(err) != 404 {
		t.Fatalf("delete other user: %v", err)
	}
	if err := s.Delete(ctx, "u1", f.ID); err != nil {
		t.Fatal(err)
	}
	if n, _ := s.Count(ctx, "u1"); n != 1 {
		t.Fatalf("count: %d", n)
	}
	if err := s.Erase(ctx, "u1"); err != nil {
		t.Fatal(err)
	}
	if n, _ := s.Count(ctx, "u1"); n != 0 {
		t.Fatal("factors left after erasure")
	}
	if _, err := e.Keyring.Open(ctx, "u1", "v1:AAAA"); !errors.Is(err, cryptox.ErrShredded) {
		t.Fatalf("data key not shredded: %v", err)
	}
}
