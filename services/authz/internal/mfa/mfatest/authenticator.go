// Package mfatest provides a software WebAuthn authenticator (ES256, "none" attestation) for tests.
package mfatest

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/protocol/webauthncbor"
	"github.com/go-webauthn/webauthn/protocol/webauthncose"
)

// Authenticator is a platform authenticator holding one credential.
type Authenticator struct {
	RPID, Origin string
	ID           []byte
	key          *ecdsa.PrivateKey
	count        uint32
}

// New returns an authenticator with a fresh P-256 credential.
func New(rpID, origin string) *Authenticator {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		panic(err)
	}
	id := make([]byte, 16)
	_, _ = rand.Read(id)
	return &Authenticator{RPID: rpID, Origin: origin, ID: id, key: key}
}

// Challenge extracts the challenge of creation or request options JSON.
func Challenge(options []byte) string {
	var o struct {
		Challenge string `json:"challenge"`
	}
	if err := json.Unmarshal(options, &o); err != nil {
		panic(err)
	}
	return o.Challenge
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func (a *Authenticator) clientData(typ, challenge string) []byte {
	b, _ := json.Marshal(map[string]any{"type": typ, "challenge": challenge, "origin": a.Origin, "crossOrigin": false})
	return b
}

func (a *Authenticator) authData(flags protocol.AuthenticatorFlags, attested []byte) []byte {
	rp := sha256.Sum256([]byte(a.RPID))
	d := append(rp[:], byte(flags))
	d = binary.BigEndian.AppendUint32(d, a.count)
	return append(d, attested...)
}

func (a *Authenticator) publicKey() []byte {
	pub := a.key.PublicKey
	ecdh, err := pub.ECDH()
	if err != nil {
		panic(err)
	}
	raw := ecdh.Bytes() // 0x04 || X || Y
	b, err := webauthncbor.Marshal(map[int64]any{
		1: int64(webauthncose.EllipticKey), 3: int64(webauthncose.AlgES256), -1: int64(webauthncose.P256),
		-2: raw[1:33], -3: raw[33:65],
	})
	if err != nil {
		panic(err)
	}
	return b
}

// Register answers a registration challenge with a RegistrationResponseJSON.
func (a *Authenticator) Register(challenge string) []byte {
	attested := make([]byte, 16, 16+2+len(a.ID))
	attested = binary.BigEndian.AppendUint16(attested, uint16(len(a.ID))) //nolint:gosec // 16-byte ID
	attested = append(append(attested, a.ID...), a.publicKey()...)
	flags := protocol.FlagUserPresent | protocol.FlagUserVerified | protocol.FlagAttestedCredentialData
	obj, err := webauthncbor.Marshal(map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": a.authData(flags, attested)})
	if err != nil {
		panic(err)
	}
	b, _ := json.Marshal(map[string]any{"id": b64(a.ID), "rawId": b64(a.ID), "type": "public-key", "response": map[string]any{
		"attestationObject": b64(obj), "clientDataJSON": b64(a.clientData("webauthn.create", challenge)),
	}})
	return b
}

// Assert answers an authentication challenge with an AuthenticationResponseJSON signed by key.
func (a *Authenticator) Assert(challenge string) []byte {
	a.count++
	data := a.authData(protocol.FlagUserPresent|protocol.FlagUserVerified, nil)
	cd := a.clientData("webauthn.get", challenge)
	cdh := sha256.Sum256(cd)
	digest := sha256.Sum256(append(append([]byte{}, data...), cdh[:]...))
	sig, err := ecdsa.SignASN1(rand.Reader, a.key, digest[:])
	if err != nil {
		panic(err)
	}
	b, _ := json.Marshal(map[string]any{"id": b64(a.ID), "rawId": b64(a.ID), "type": "public-key", "response": map[string]any{
		"authenticatorData": b64(data), "clientDataJSON": b64(cd), "signature": b64(sig),
	}})
	return b
}
