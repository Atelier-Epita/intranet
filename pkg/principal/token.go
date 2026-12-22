package principal

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	issuer   = "atl-gateway"
	audience = "atl-internal"
	// TokenTTL bounds the lifetime of forwarded principal tokens.
	TokenTTL = 2 * time.Minute
)

// claims embeds Principal next to the registered claims it needs; Principal.ID is "sub".
type claims struct {
	Principal
	Issuer    string           `json:"iss"`
	Audience  jwt.ClaimStrings `json:"aud"`
	IssuedAt  *jwt.NumericDate `json:"iat"`
	ExpiresAt *jwt.NumericDate `json:"exp"`
}

func (c claims) GetExpirationTime() (*jwt.NumericDate, error) { return c.ExpiresAt, nil }
func (c claims) GetIssuedAt() (*jwt.NumericDate, error)       { return c.IssuedAt, nil }
func (c claims) GetNotBefore() (*jwt.NumericDate, error)      { return nil, nil }
func (c claims) GetIssuer() (string, error)                   { return c.Issuer, nil }
func (c claims) GetSubject() (string, error)                  { return c.ID, nil }
func (c claims) GetAudience() (jwt.ClaimStrings, error)       { return c.Audience, nil }

// TokenSigner issues principal tokens; Signer implements it.
type TokenSigner interface {
	Sign(p Principal) (string, error)
}

// Signer issues principal tokens.
type Signer struct {
	key ed25519.PrivateKey
	now func() time.Time
}

// NewSigner returns a signer for a base64 (std) encoded Ed25519 seed or private key.
func NewSigner(b64 string) (*Signer, error) {
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, fmt.Errorf("principal: decode key: %w", err)
	}
	switch len(raw) {
	case ed25519.SeedSize:
		return &Signer{key: ed25519.NewKeyFromSeed(raw), now: time.Now}, nil
	case ed25519.PrivateKeySize:
		return &Signer{key: ed25519.PrivateKey(raw), now: time.Now}, nil
	}
	return nil, errors.New("principal: invalid private key size")
}

// PublicKey returns the base64 public key matching the signer.
func (s *Signer) PublicKey() string {
	return base64.StdEncoding.EncodeToString(s.key.Public().(ed25519.PublicKey))
}

// Sign returns a signed token for p.
func (s *Signer) Sign(p Principal) (string, error) {
	now := s.now()
	c := claims{
		Principal: p,
		Issuer:    issuer,
		Audience:  jwt.ClaimStrings{audience},
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(TokenTTL)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodEdDSA, c).SignedString(s.key)
}

// Verifier validates principal tokens.
type Verifier struct {
	key ed25519.PublicKey
	now func() time.Time
}

// NewVerifier returns a verifier for a base64 (std) encoded Ed25519 public key.
func NewVerifier(b64 string) (*Verifier, error) {
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil, errors.New("principal: invalid public key")
	}
	return &Verifier{key: ed25519.PublicKey(raw), now: time.Now}, nil
}

// Verify parses and validates a token.
func (v *Verifier) Verify(token string) (Principal, error) {
	var c claims
	_, err := jwt.ParseWithClaims(token, &c, func(*jwt.Token) (any, error) { return v.key, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodEdDSA.Alg()}),
		jwt.WithIssuer(issuer), jwt.WithAudience(audience), jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(v.now), jwt.WithLeeway(5*time.Second))
	if err != nil {
		return Principal{}, fmt.Errorf("principal: %w", err)
	}
	switch c.Kind {
	case KindUser, KindAPIKey, KindService:
		if c.ID == "" {
			return Principal{}, errors.New("principal: missing subject")
		}
	case KindAnonymous:
	default:
		return Principal{}, fmt.Errorf("principal: unknown kind %q", c.Kind)
	}
	return c.Principal, nil
}
