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
	n, err := s.st.CountMFAFailures(ctx, userID, s.now())
	switch {
	case err != nil:
		return err
	case n >= MaxFailures:
		return ErrLocked
	}
	factors, err := s.st.FindFactors(ctx, userID)
	switch {
	case err != nil:
		return err
	case len(factors) == 0:
		return ErrNotEnrolled
	}
	var use func(ctx context.Context) error
	var f model.Factor
	switch p.Kind {
	case model.FactorTOTP:
		var step int64
		if f, step, err = s.checkTOTP(ctx, userID, factors, p.Code); err != nil {
			return err
		}
		if step != 0 {
			use = func(ctx context.Context) error {
				ok, err := s.st.UseTOTP(ctx, f.ID, step, s.now())
				if err == nil && !ok {
					err = errReplay
				}
				return err
			}
		}
	case model.FactorWebAuthn:
		if f, use, err = s.checkAssertion(ctx, userID, factors, p); err != nil {
			return err
		}
	default:
		return ErrKind
	}
	if use != nil {
		err = s.st.Audited(ctx, func(ctx context.Context) error {
			if err := use(ctx); err != nil {
				return err
			}
			return s.st.ClearMFAFailures(ctx, userID)
		}, record(ctx, "verify", userID, f.ID, f.Kind, audit.Success))
		if !errors.Is(err, errReplay) {
			return err
		}
	}
	return s.fail(ctx, userID, p.Kind)
}

// fail records a failed verification and returns ErrInvalid.
func (s *Service) fail(ctx context.Context, userID string, kind model.FactorKind) error {
	err := s.st.Audited(ctx, func(ctx context.Context) error { return s.st.AddMFAFailure(ctx, userID, s.now()) },
		record(ctx, "verify", userID, "", kind, audit.Denied))
	if err != nil {
		return err
	}
	return ErrInvalid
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
		return f, func(ctx context.Context) error { return s.st.UseCredential(ctx, f.ID, string(raw), s.now()) }, nil
	}
	return model.Factor{}, nil, nil
}
