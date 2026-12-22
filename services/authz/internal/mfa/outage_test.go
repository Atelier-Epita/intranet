package mfa_test

import (
	"context"
	"testing"

	"github.com/Atelier-Epita/intranet/services/authz/internal/mfa"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/testenv"
)

// TestStoreOutage checks that every operation reports a database outage instead of succeeding.
func TestStoreOutage(t *testing.T) {
	e := testenv.New(t, "")
	ctx := context.Background()
	if err := e.Mongo.Disconnect(ctx); err != nil {
		t.Fatal(err)
	}
	s := e.MFA
	for name, call := range map[string]func() error{
		"erase":     func() error { return s.Erase(ctx, "u1") },
		"challenge": func() error { _, err := s.Challenge(ctx, "u1"); return err },
		"verify totp": func() error {
			return s.Verify(ctx, "u1", mfa.Proof{Kind: model.FactorTOTP, Code: "123456"})
		},
		"verify webauthn": func() error {
			return s.Verify(ctx, "u1", mfa.Proof{Kind: model.FactorWebAuthn, ChallengeID: "c1", Credential: []byte("{}")})
		},
	} {
		if err := call(); err == nil {
			t.Errorf("%s: no error during outage", name)
		}
	}
}
