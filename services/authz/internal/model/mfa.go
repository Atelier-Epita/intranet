package model

import (
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
)

// FactorKind is the type of a second factor.
type FactorKind string

// Second factor kinds.
const (
	FactorTOTP     FactorKind = "totp"
	FactorWebAuthn FactorKind = "webauthn"
)

// Factor is a second factor (TOTP app or WebAuthn security key / passkey) of a user.
type Factor struct {
	ID         string     `bson:"_id" json:"id"`
	UserID     string     `bson:"user_id" json:"-"`
	Kind       FactorKind `bson:"kind" json:"kind"`
	Name       string     `bson:"name" json:"name"`
	CreatedAt  time.Time  `bson:"created_at" json:"created_at"`
	LastUsedAt *time.Time `bson:"last_used_at,omitempty" json:"last_used_at,omitempty"`
	// Pending marks a TOTP factor whose first code was not confirmed yet.
	Pending bool `bson:"pending" json:"-"`
	// PendingUntil expires unconfirmed factors (TTL index); unset once confirmed.
	PendingUntil *time.Time `bson:"pending_until,omitempty" json:"-"`
	// Secret is the TOTP secret sealed with the user's data key.
	Secret string `bson:"secret,omitempty" json:"-"`
	// LastStep is the last accepted TOTP time step (replay protection).
	LastStep int64 `bson:"last_step" json:"-"`
	// CredentialID is the base64url WebAuthn credential ID.
	CredentialID string `bson:"credential_id,omitempty" json:"-"`
	// Credential is the go-webauthn Credential JSON (public key, sign counter, flags).
	Credential string `bson:"credential,omitempty" json:"-"`
}

// FactorARN returns the identifier of a second factor.
func FactorARN(id string) arn.ARN { return arn.New(Service, arn.Wildcard, "mfa", id) }

// Ceremony is the single-use server state of a WebAuthn registration or assertion.
type Ceremony struct {
	ID      string `bson:"_id"`
	UserID  string `bson:"user_id"`
	Purpose string `bson:"purpose"`
	// Name is the factor name of a registration.
	Name string `bson:"name,omitempty"`
	// Session is the go-webauthn SessionData JSON (challenge, allowed credentials).
	Session   string    `bson:"session"`
	ExpiresAt time.Time `bson:"expires_at"`
}

// Ceremony purposes.
const (
	CeremonyRegister = "register"
	CeremonyStepUp   = "step_up"
)
