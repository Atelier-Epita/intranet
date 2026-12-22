package mfa

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// errReplay aborts the transaction of an already used TOTP code.
var errReplay = errors.New("mfa: code already used")

// Challenge lists the step-up methods of a user.
type Challenge struct {
	HasFactors bool
	TOTP       bool
	// WebAuthnID and WebAuthnOptions (PublicKeyCredentialRequestOptionsJSON) are set when the user
	// has security keys.
	WebAuthnID      string
	WebAuthnOptions json.RawMessage
}

// Proof is a second factor presented to step up.
type Proof struct {
	Kind        model.FactorKind
	ChallengeID string
	Credential  []byte
	Code        string
}

// Challenge returns the step-up methods of a user and starts a WebAuthn assertion when it has
// security keys.
func (s *Service) Challenge(ctx context.Context, userID string) (Challenge, error) {
	factors, err := s.st.FindFactors(ctx, userID)
	if err != nil || len(factors) == 0 {
		return Challenge{}, err
	}
	out := Challenge{HasFactors: true}
	for _, f := range factors {
		out.TOTP = out.TOTP || f.Kind == model.FactorTOTP
	}
	creds, err := credentials(factors)
	if err != nil || len(creds) == 0 {
		return out, err
	}
	assertion, sess, err := s.wa.BeginLogin(user{id: userID, creds: creds}, webauthn.WithUserVerification(protocol.VerificationPreferred))
	if err != nil {
		return out, err
	}
	if out.WebAuthnOptions, err = json.Marshal(assertion.Response); err != nil {
		return out, err
	}
	out.WebAuthnID, err = s.saveCeremony(ctx, userID, model.CeremonyStepUp, "", sess)
	return out, err
}

// Verify checks a second factor of a user. It returns ErrLocked after MaxFailures failures within
// store.MFAFailureWindow, ErrNotEnrolled without factor, ErrKind for an unknown kind and ErrInvalid
// when the proof is wrong; every ErrInvalid counts toward the lockout.
func (s *Service) Verify(ctx context.Context, userID string, p Proof) error {
	now := s.now.Now()
	attempt, ok, err := s.st.ReserveMFAAttempt(ctx, userID, now, MaxFailures)
	switch {
	case err != nil:
		return err
	case !ok:
		return ErrLocked
	}
	f, use, err := s.checkProof(ctx, userID, p)
	if err != nil {
		return errors.Join(err, s.st.ReleaseMFAAttempt(ctx, attempt))
	}
	if use != nil {
		err = s.audited(ctx, record(ctx, "verify", userID, f.ID, f.Kind, audit.Success), func(ctx context.Context) error {
			if err := use(ctx); err != nil {
				return err
			}
			return s.st.ClearMFAFailures(ctx, userID)
		})
		if !errors.Is(err, errReplay) {
			return err
		}
	}
	err = s.audited(ctx, record(ctx, "verify", userID, "", p.Kind, audit.Denied), func(ctx context.Context) error {
		return s.st.FailMFAAttempt(ctx, attempt, userID, now)
	})
	if err != nil {
		return err
	}
	return ErrInvalid
}

// checkProof returns the factor matching p and the function recording its use, nil when p is wrong.
func (s *Service) checkProof(ctx context.Context, userID string, p Proof) (model.Factor, func(context.Context) error, error) {
	factors, err := s.st.FindFactors(ctx, userID)
	switch {
	case err != nil:
		return model.Factor{}, nil, err
	case len(factors) == 0:
		return model.Factor{}, nil, ErrNotEnrolled
	case p.Kind == model.FactorWebAuthn:
		return s.checkAssertion(ctx, userID, factors, p)
	case p.Kind != model.FactorTOTP:
		return model.Factor{}, nil, ErrKind
	}
	f, step, err := s.checkTOTP(ctx, userID, factors, p.Code)
	if err != nil || step == 0 {
		return f, nil, err
	}
	return f, func(ctx context.Context) error {
		ok, err := s.st.UseTOTP(ctx, f.ID, step, s.now.Now())
		if err == nil && !ok {
			err = errReplay
		}
		return err
	}, nil
}

// checkAssertion validates a WebAuthn assertion against the user's security keys. It returns a nil
// use function when the assertion is invalid.
func (s *Service) checkAssertion(ctx context.Context, userID string, factors []model.Factor, p Proof) (model.Factor, func(context.Context) error, error) {
	_, sess, found, err := s.takeCeremony(ctx, userID, p.ChallengeID, model.CeremonyStepUp)
	if err != nil || !found {
		return model.Factor{}, nil, err
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(p.Credential)
	if err != nil {
		return model.Factor{}, nil, nil
	}
	creds, err := credentials(factors)
	if err != nil {
		return model.Factor{}, nil, err
	}
	cred, err := s.wa.ValidateLogin(user{id: userID, creds: creds}, sess, parsed)
	if err != nil || cred.Authenticator.CloneWarning {
		return model.Factor{}, nil, nil
	}
	id := credentialID(cred.ID)
	for _, f := range factors {
		if f.CredentialID != id {
			continue
		}
		raw, err := json.Marshal(cred)
		if err != nil {
			return f, nil, err
		}
		return f, func(ctx context.Context) error { return s.st.UseCredential(ctx, f.ID, string(raw), s.now.Now()) }, nil
	}
	return model.Factor{}, nil, nil
}
