// Package cryptox implements envelope encryption with per-subject data keys.
//
// Each subject (user, external person, ...) gets its own data encryption key
// (DEK), wrapped by a key encryption key (KEK). Deleting the wrapped DEK makes
// the subject data unreadable (crypto-shredding).
package cryptox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
)

// KEK wraps and unwraps data keys.
type KEK interface {
	ID() string
	Wrap(dek []byte) ([]byte, error)
	Unwrap(wrapped []byte) ([]byte, error)
}

// AESKEK is a KEK backed by a 256-bit AES-GCM key held in memory.
// The key material comes from Barbican in production and from env locally.
type AESKEK struct {
	id   string
	aead cipher.AEAD
	// others are the KEKs that only unwrap, by ID (see WithDecryptOnly).
	others map[string]*AESKEK
}

// NewAESKEK builds a KEK from a 32-byte key.
func NewAESKEK(key []byte) (*AESKEK, error) {
	if len(key) != 32 {
		return nil, errors.New("cryptox: KEK must be 32 bytes")
	}
	aead, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(key)
	return &AESKEK{id: hex.EncodeToString(sum[:8]), aead: aead}, nil
}

// NewAESKEKFromBase64 decodes a base64 (std) key.
func NewAESKEKFromBase64(s string) (*AESKEK, error) {
	key, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("cryptox: decode KEK: %w", err)
	}
	return NewAESKEK(key)
}

// ID identifies the KEK (fingerprint), stored next to wrapped keys for rotation.
func (k *AESKEK) ID() string { return k.id }

// WithDecryptOnly returns k also able to unwrap the keys wrapped by others, during a rotation.
func (k *AESKEK) WithDecryptOnly(others ...*AESKEK) *AESKEK {
	out := &AESKEK{id: k.id, aead: k.aead, others: map[string]*AESKEK{}}
	for _, o := range others {
		out.others[o.id] = o
	}
	return out
}

// UnwrapWith decrypts a DEK wrapped by the KEK of the given ID.
func (k *AESKEK) UnwrapWith(id string, wrapped []byte) ([]byte, error) {
	if o := k.others[id]; id != k.id && o != nil {
		return o.Unwrap(wrapped)
	}
	return k.Unwrap(wrapped)
}

// Wrap encrypts a DEK.
func (k *AESKEK) Wrap(dek []byte) ([]byte, error) { return seal(k.aead, dek, []byte("dek")) }

// Unwrap decrypts a DEK.
func (k *AESKEK) Unwrap(wrapped []byte) ([]byte, error) { return open(k.aead, wrapped, []byte("dek")) }

func newGCM(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("cryptox: cipher: %w", err)
	}
	return cipher.NewGCM(block)
}

func seal(aead cipher.AEAD, plaintext, aad []byte) ([]byte, error) {
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return aead.Seal(nonce, nonce, plaintext, aad), nil
}

func open(aead cipher.AEAD, data, aad []byte) ([]byte, error) {
	if len(data) < aead.NonceSize() {
		return nil, ErrCorrupted
	}
	out, err := aead.Open(nil, data[:aead.NonceSize()], data[aead.NonceSize():], aad)
	if err != nil {
		return nil, ErrCorrupted
	}
	return out, nil
}

// ErrCorrupted is returned when ciphertext cannot be authenticated.
var ErrCorrupted = errors.New("cryptox: ciphertext corrupted or wrong key")
