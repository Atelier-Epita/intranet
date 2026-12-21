package link

import (
	"encoding/base64"
	"fmt"
	"io"
	"regexp"
)

// idPattern is a URL-safe base64 ID (RFC 4648 §5, no padding).
var idPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,22}$`)

// ValidID reports whether id has the shape of a short link ID.
func ValidID(id string) bool { return idPattern.MatchString(id) }

// newID reads enough random bytes for n URL-safe base64 characters (6 bits each).
func newID(r io.Reader, n int) (string, error) {
	b := make([]byte, (n*6+7)/8)
	if _, err := io.ReadFull(r, b); err != nil {
		return "", fmt.Errorf("link: random id: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b)[:n], nil
}
