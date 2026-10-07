package provider

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
)

// ParseRSAPrivateKey reads an RSA private key in PEM (PKCS#1 or PKCS#8), raw or base64 encoded
// (env vars cannot always hold multi-line values).
func ParseRSAPrivateKey(s string) (*rsa.PrivateKey, error) {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "-----") {
		raw, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			return nil, errors.New("provider: private key is neither PEM nor base64 PEM")
		}
		s = string(raw)
	}
	block, _ := pem.Decode([]byte(s))
	if block == nil {
		return nil, errors.New("provider: private key is not PEM")
	}
	if k, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return k, nil
	}
	k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("provider: parse private key: %w", err)
	}
	rk, ok := k.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("provider: private key is not RSA")
	}
	return rk, nil
}

// SignRS256 signs data with RSASSA-PKCS1-v1_5 SHA-256.
func SignRS256(key *rsa.PrivateKey, data []byte) ([]byte, error) {
	sum := sha256.Sum256(data)
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		return nil, fmt.Errorf("provider: sign: %w", err)
	}
	return sig, nil
}
