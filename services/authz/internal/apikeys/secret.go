package apikeys

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/hex"
	"strings"
)

const (
	keyPrefix    = "atl"
	prefixLength = 8
	alphabet     = "abcdefghijklmnopqrstuvwxyz0123456789"
)

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

// generate returns a new public prefix and the full raw key "atl_<prefix>_<secret>".
func generate() (prefix, raw string) {
	buf := make([]byte, prefixLength)
	_, _ = rand.Read(buf)
	p := make([]byte, prefixLength)
	for i, b := range buf {
		p[i] = alphabet[int(b)%len(alphabet)]
	}
	secret := make([]byte, 32)
	_, _ = rand.Read(secret)
	prefix = string(p)
	return prefix, keyPrefix + "_" + prefix + "_" + strings.ToLower(b32.EncodeToString(secret))
}

// parse splits a raw key; ok is false when the format is wrong.
func parse(raw string) (prefix string, ok bool) {
	parts := strings.SplitN(raw, "_", 3)
	if len(parts) != 3 || parts[0] != keyPrefix || len(parts[1]) != prefixLength || len(parts[2]) < 32 || len(raw) > 128 {
		return "", false
	}
	return parts[1], true
}

// hash returns the peppered HMAC-SHA256 of a raw key.
func hash(pepper []byte, raw string) string {
	m := hmac.New(sha256.New, pepper)
	m.Write([]byte(raw))
	return hex.EncodeToString(m.Sum(nil))
}

// equal compares two hashes in constant time.
func equal(a, b string) bool { return hmac.Equal([]byte(a), []byte(b)) }
