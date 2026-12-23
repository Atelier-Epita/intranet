package production

import (
	"crypto/rand"
	"strings"
)

// crockford is the Crockford base32 alphabet (no I, L, O, U: unambiguous on labels).
const crockford = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// CodePrefix starts every production code (inventory codes start with "A-").
const CodePrefix = "P-"

const codeLen = 8

// NewCode returns a random short code ("P-7K3QZ0MD", 40 random bits).
func NewCode() string {
	var b [codeLen]byte
	_, _ = rand.Read(b[:])
	for i := range b {
		b[i] = crockford[b[i]%32]
	}
	return CodePrefix + string(b[:])
}

// NormalizeCode canonicalises a scanned or typed code ("p-7k3qz0md", "P7K3QZOMD" → "P-7K3QZ0MD").
func NormalizeCode(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	switch {
	case strings.HasPrefix(s, CodePrefix):
		s = s[len(CodePrefix):]
	case strings.HasPrefix(s, "P") && len(s) == codeLen+1:
		s = s[1:]
	}
	return CodePrefix + strings.NewReplacer("O", "0", "I", "1", "L", "1").Replace(s)
}

// IsCode reports whether s looks like a production code once normalised.
func IsCode(s string) bool {
	s = strings.ToUpper(strings.TrimSpace(s))
	if strings.HasPrefix(s, CodePrefix) {
		return len(s) == len(CodePrefix)+codeLen
	}
	return strings.HasPrefix(s, "P") && len(s) == codeLen+1
}
