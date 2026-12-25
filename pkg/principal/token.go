package principal

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	issuer   = "atl-gateway"
	audience = "atl-internal"
	// TokenTTL bounds the lifetime of forwarded principal tokens.
	TokenTTL = 2 * time.Minute
	// Gateway is the name of the gateway, the only signer of users, API keys, step-ups and admin mode.
	Gateway = "gateway"
	// keyHeader names the signer of a token ("kid"); without it, the token is one of the gateway.
	keyHeader = "kid"
)

// delegates are the services allowed to sign delegated principals.
var delegates = map[string]bool{"events": true}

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

// signerOf names the holder of the key that must sign p.
func signerOf(p Principal) string {
	switch p.Kind {
	case KindService:
		return p.ID
	case KindDelegated:
		return p.Delegate
	}
	return Gateway
}

// Sign returns a signed token for p. It is only valid when the key is the one of the signer of p.
func (s *Signer) Sign(p Principal) (string, error) {
	now := s.now()
	c := claims{
		Principal: p,
		Issuer:    issuer,
		Audience:  jwt.ClaimStrings{audience},
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(TokenTTL)),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodEdDSA, c)
	t.Header[keyHeader] = signerOf(p)
	return t.SignedString(s.key)
}

// Verifier validates principal tokens: the key of the gateway asserts anybody but the other services, the
// key of a service only this service (and the users it is a delegate of).
type Verifier struct {
	gateway ed25519.PublicKey
	// services is empty in development, where every service signs with the key of the gateway.
	services map[string]ed25519.PublicKey
	now      func() time.Time
}

func parsePublic(b64 string) (ed25519.PublicKey, error) {
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil, errors.New("principal: invalid public key")
	}
	return raw, nil
}

// NewVerifier returns a verifier for the base64 (std) encoded Ed25519 public key of the gateway and those of
// the services, given as "name=key". Every key must be distinct.
func NewVerifier(gateway string, services ...string) (*Verifier, error) {
	key, err := parsePublic(gateway)
	if err != nil {
		return nil, err
	}
	v := &Verifier{gateway: key, services: map[string]ed25519.PublicKey{}, now: time.Now}
	owners := map[string]string{string(key): Gateway}
	for _, s := range services {
		name, b64, _ := strings.Cut(s, "=")
		name = strings.TrimSpace(name)
		key, err := parsePublic(strings.TrimSpace(b64))
		if err != nil || name == "" || name == Gateway || v.services[name] != nil {
			return nil, fmt.Errorf("principal: invalid service key %q", name)
		}
		if owner, ok := owners[string(key)]; ok {
			return nil, fmt.Errorf("principal: %s and %s share a key", name, owner)
		}
		owners[string(key)] = name
		v.services[name] = key
	}
	return v, nil
}

// CheckSigner reports an error when the tokens s signs for the service would be refused.
func (v *Verifier) CheckSigner(service string, s *Signer) error {
	if len(v.services) > 0 && !v.services[service].Equal(s.key.Public()) {
		return fmt.Errorf("principal: the signing key of %s does not match its public key", service)
	}
	return nil
}

// key returns the key of the signer named by a token.
func (v *Verifier) key(t *jwt.Token) (any, error) {
	name, named := t.Header[keyHeader].(string)
	if !named || name == Gateway || len(v.services) == 0 {
		return v.gateway, nil
	}
	if key, ok := v.services[name]; ok {
		return key, nil
	}
	return nil, errors.New("unknown signer")
}

// Verify parses and validates a token.
func (v *Verifier) Verify(token string) (Principal, error) {
	var c claims
	t, err := jwt.ParseWithClaims(token, &c, v.key,
		jwt.WithValidMethods([]string{jwt.SigningMethodEdDSA.Alg()}),
		jwt.WithIssuer(issuer), jwt.WithAudience(audience), jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(v.now), jwt.WithLeeway(5*time.Second))
	if err != nil {
		return Principal{}, fmt.Errorf("principal: %w", err)
	}
	signer := Gateway
	if name, ok := t.Header[keyHeader].(string); ok {
		signer = name
	}
	if err := c.valid(signer); err != nil {
		return Principal{}, err
	}
	return c.Principal, nil
}

// valid checks that signer may assert p.
func (p Principal) valid(signer string) error {
	switch p.Kind {
	case KindUser, KindAPIKey, KindService, KindDelegated:
		if p.ID == "" {
			return errors.New("principal: missing subject")
		}
	case KindAnonymous:
	default:
		return fmt.Errorf("principal: unknown kind %q", p.Kind)
	}
	if signerOf(p) != signer {
		return fmt.Errorf("principal: %q may not assert this principal", signer)
	}
	if p.Kind != KindService && p.Kind != KindDelegated {
		return nil
	}
	if p.Kind == KindDelegated && !delegates[signer] {
		return fmt.Errorf("principal: %q may not act for a user", signer)
	}
	if p.AdminMode || p.Bearer || p.ACR != "" || !p.AuthTime.IsZero() || p.OwnerKind != "" || p.OwnerID != "" {
		return errors.New("principal: a service cannot hold user claims")
	}
	return nil
}
