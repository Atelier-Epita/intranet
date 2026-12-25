package mfa

import (
	"context"
	"crypto/subtle"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// TOTP parameters (RFC 6238 defaults understood by every authenticator app).
const (
	totpPeriod = 30
	totpDigits = otp.DigitsSix
)

var totpOpts = totp.ValidateOpts{Period: totpPeriod, Digits: totpDigits, Algorithm: otp.AlgorithmSHA1}

// NewTOTP is a pending TOTP factor with its secret, shown only once.
type NewTOTP struct {
	Factor     model.Factor
	Secret     string
	OTPAuthURI string
}

// validCode reports whether code has the TOTP format.
func validCode(code string) bool {
	if len(code) != int(totpDigits) {
		return false
	}
	for _, c := range code {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// matchStep returns the time step of code within one step of now, or 0 when it does not match.
func matchStep(secret, code string, now time.Time) int64 {
	if !validCode(code) {
		return 0
	}
	cur := now.Unix() / totpPeriod
	for _, step := range []int64{cur - 1, cur, cur + 1} {
		want, err := totp.GenerateCodeCustom(secret, time.Unix(step*totpPeriod, 0), totpOpts)
		if err == nil && subtle.ConstantTimeCompare([]byte(want), []byte(code)) == 1 {
			return step
		}
	}
	return 0
}

// totpField names the secret of a factor in the keyring: it cannot stand for the one of another factor.
func totpField(id string) string { return "totp/" + id }

// CreateTOTP creates a pending TOTP factor; it becomes usable once confirmed with a code.
func (s *Service) CreateTOTP(ctx context.Context, userID, name string) (NewTOTP, error) {
	if err := s.checkName(ctx, userID, &name); err != nil {
		return NewTOTP{}, err
	}
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer: s.issuer, AccountName: name, Period: totpPeriod, Digits: totpDigits, Algorithm: otp.AlgorithmSHA1,
	})
	if err != nil {
		return NewTOTP{}, problem.Internal(err)
	}
	id := ids.New()
	sealed, err := s.keys.SealField(ctx, userID, totpField(id), key.Secret())
	if err != nil {
		return NewTOTP{}, problem.Internal(err)
	}
	now := s.now.Now()
	until := now.Add(PendingTTL)
	f := model.Factor{ID: id, UserID: userID, Kind: model.FactorTOTP, Name: name, CreatedAt: now,
		Pending: true, PendingUntil: &until, Secret: sealed}
	err = s.insert(ctx, f)
	if err != nil {
		return NewTOTP{}, problem.Internal(err)
	}
	return NewTOTP{Factor: f, Secret: key.Secret(), OTPAuthURI: key.URL()}, nil
}

// ConfirmTOTP activates a pending TOTP factor with a first valid code.
func (s *Service) ConfirmTOTP(ctx context.Context, userID, id, code string) (model.Factor, error) {
	now := s.now.Now()
	f, found, err := s.st.Factor(ctx, userID, id)
	switch {
	case err != nil:
		return f, problem.Internal(err)
	case !found || f.Kind != model.FactorTOTP || (f.PendingUntil != nil && !now.Before(*f.PendingUntil)):
		return f, notFound()
	case !f.Pending:
		return f, problem.Conflict("mfa_factor_confirmed", "this second factor is already confirmed")
	}
	secret, err := s.keys.OpenField(ctx, userID, totpField(f.ID), f.Secret)
	if err != nil {
		return f, problem.Internal(err)
	}
	step := matchStep(secret, code, now)
	if step == 0 {
		return f, problem.Validation(map[string]string{"code": "invalid"})
	}
	err = s.audited(ctx, record(ctx, "confirm", userID, f.ID, f.Kind, audit.Success), func(ctx context.Context) error {
		return s.st.ConfirmFactor(ctx, f.ID, step, now)
	})
	if err != nil {
		return f, problem.Internal(err)
	}
	f.Pending, f.PendingUntil, f.LastStep, f.LastUsedAt = false, nil, step, &now
	return f, nil
}

// checkTOTP returns the TOTP factor and time step matching code, if any.
func (s *Service) checkTOTP(ctx context.Context, userID string, factors []model.Factor, code string) (model.Factor, int64, error) {
	now := s.now.Now()
	for _, f := range factors {
		if f.Kind != model.FactorTOTP {
			continue
		}
		secret, err := s.keys.OpenField(ctx, userID, totpField(f.ID), f.Secret)
		if err != nil {
			return f, 0, err
		}
		if step := matchStep(secret, code, now); step != 0 {
			return f, step, nil
		}
	}
	return model.Factor{}, 0, nil
}
