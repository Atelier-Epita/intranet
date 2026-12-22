// Package mfa registers, stores and verifies the second factors of users (TOTP apps and WebAuthn
// security keys / passkeys) used to step up a session.
package mfa

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
)

// Limits.
const (
	// MaxFactors bounds the confirmed factors of a user.
	MaxFactors = 10
	// MaxFailures failed verifications within store.MFAFailureWindow lock verification.
	MaxFailures = 5
	// CeremonyTTL bounds WebAuthn ceremonies.
	CeremonyTTL = 5 * time.Minute
	// PendingTTL bounds the confirmation of a new TOTP factor.
	PendingTTL = 15 * time.Minute
	maxName    = 64
)

// Step-up verification errors.
var (
	ErrLocked      = errors.New("mfa: too many failed verifications")
	ErrNotEnrolled = errors.New("mfa: no second factor")
	ErrInvalid     = errors.New("mfa: verification failed")
	ErrKind        = errors.New("mfa: unknown factor kind")
)

// Config holds the WebAuthn relying party settings.
type Config struct {
	RPID    string
	RPName  string
	Origins []string
}

// Service runs second factor commands.
type Service struct {
	st     *store.Store
	keys   *cryptox.Keyring
	wa     *webauthn.WebAuthn
	issuer string
	now    clock.Func
}

// New returns a service; keys seals TOTP secrets with the per-user data key.
func New(st *store.Store, keys *cryptox.Keyring, cfg Config) (*Service, error) {
	wa, err := webauthn.New(&webauthn.Config{RPID: cfg.RPID, RPDisplayName: cfg.RPName, RPOrigins: cfg.Origins})
	if err != nil {
		return nil, err
	}
	return &Service{st: st, keys: keys, wa: wa, issuer: cfg.RPName}, nil
}

func notFound() *problem.Problem {
	return problem.NotFound("mfa_factor_not_found", "second factor not found")
}

func record(ctx context.Context, action, userID, factorID string, kind model.FactorKind, outcome audit.Outcome) audit.Record {
	res := ""
	if factorID != "" {
		res = model.FactorARN(factorID).String()
	}
	r := audit.New(ctx, model.Service, "authz.mfa."+action, res, outcome).WithRef("user_id", userID)
	if kind != "" {
		r = r.WithRef("kind", string(kind))
	}
	return r
}

// audited runs fn in a transaction that also enqueues rec.
func (s *Service) audited(ctx context.Context, rec audit.Record, fn func(ctx context.Context) error) error {
	return s.st.Tx(ctx, []audit.Record{rec}, fn)
}

// checkName trims and validates a factor name, then enforces MaxFactors.
func (s *Service) checkName(ctx context.Context, userID string, name *string) error {
	*name = strings.TrimSpace(*name)
	switch {
	case *name == "":
		return problem.Validation(map[string]string{"name": "required"})
	case utf8.RuneCountInString(*name) > maxName:
		return problem.Validation(map[string]string{"name": "too_long"})
	}
	n, err := s.Count(ctx, userID)
	if err == nil && n >= MaxFactors {
		err = problem.Conflict("mfa_factor_limit", "too many second factors")
	}
	return err
}

// Count returns the number of confirmed factors of a user.
func (s *Service) Count(ctx context.Context, userID string) (int64, error) {
	n, err := s.st.CountFactors(ctx, userID)
	if err != nil {
		return 0, problem.Unavailable("factor store unavailable").Wrap(err)
	}
	return n, nil
}

// List returns a page of the confirmed factors of a user.
func (s *Service) List(ctx context.Context, userID, after string, limit int) ([]model.Factor, error) {
	fs, err := s.st.ListFactors(ctx, userID, after, limit)
	if err != nil {
		return nil, problem.Unavailable("factor store unavailable").Wrap(err)
	}
	return fs, nil
}

// insert stores a new factor.
func (s *Service) insert(ctx context.Context, f model.Factor) error {
	return s.audited(ctx, record(ctx, "create", f.UserID, f.ID, f.Kind, audit.Success), func(ctx context.Context) error {
		return s.st.InsertFactor(ctx, f)
	})
}

// Delete removes a factor of a user.
func (s *Service) Delete(ctx context.Context, userID, id string) error {
	f, found, err := s.st.Factor(ctx, userID, id)
	switch {
	case err != nil:
		return problem.Internal(err)
	case !found:
		return notFound()
	}
	err = s.audited(ctx, record(ctx, "delete", userID, id, f.Kind, audit.Success), func(ctx context.Context) error {
		return s.st.DeleteFactor(ctx, userID, id)
	})
	if err != nil {
		return problem.Internal(err)
	}
	return nil
}

// Erase removes every factor of an erased user and destroys the key of its TOTP secrets.
func (s *Service) Erase(ctx context.Context, userID string) error {
	err := s.audited(ctx, record(ctx, "erase", userID, "", "", audit.Success), func(ctx context.Context) error {
		return s.st.DeleteUserMFA(ctx, userID)
	})
	if err != nil {
		return err
	}
	return s.keys.Shred(ctx, userID)
}
