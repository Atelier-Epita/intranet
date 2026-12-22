// Package shortcode generates and reads the codes printed on labels ("A-7K3QZ0MD").
package shortcode

import (
	"crypto/rand"
	"strings"
)

// crockford is the Crockford base32 alphabet (no I, L, O, U: unambiguous on labels).
const crockford = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// symbols is the number of base32 symbols of a code (40 random bits).
const symbols = 8

// Prefix is the letter telling what a code identifies.
type Prefix string

// Code prefixes ("P" belongs to the production items of the sales service).
const (
	Item     Prefix = "A"
	Location Prefix = "L"
)

// New returns a random code of p.
func New(p Prefix) string {
	var b [symbols]byte
	_, _ = rand.Read(b[:])
	for i := range b {
		b[i] = crockford[b[i]%32]
	}
	return string(p) + "-" + string(b[:])
}

// Normalize canonicalises a scanned or typed code of p ("a-7k3qz0md", "A7K3QZOMD" → "A-7K3QZ0MD").
func Normalize(p Prefix, s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	if rest, ok := strings.CutPrefix(s, string(p)+"-"); ok {
		s = rest
	} else if rest, ok := strings.CutPrefix(s, string(p)); ok && len(rest) == symbols {
		s = rest
	}
	return string(p) + "-" + strings.NewReplacer("O", "0", "I", "1", "L", "1").Replace(s)
}
