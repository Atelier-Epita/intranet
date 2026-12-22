package link

import (
	"bytes"
	"crypto/rand"
	"strings"
	"testing"
)

func TestNewID(t *testing.T) {
	for n := 1; n <= MaxLength; n++ {
		id, err := newID(rand.Reader, n)
		if err != nil || len(id) != n || !ValidID(id) {
			t.Fatalf("newID(%d) = %q, %v", n, id, err)
		}
	}
	// 0xFB 0xFF 0xFF encodes to "-___": URL-safe symbols, no padding.
	if id, _ := newID(bytes.NewReader([]byte{0xfb, 0xff, 0xff}), 3); id != "-__" {
		t.Fatalf("url-safe alphabet: %q", id)
	}
	if _, err := newID(bytes.NewReader(nil), 6); err == nil {
		t.Fatal("short read accepted")
	}
	for _, id := range []string{"", "ab+c", "ab/c", "a=", "a.b", strings.Repeat("a", 23)} {
		if ValidID(id) {
			t.Errorf("ValidID(%q)", id)
		}
	}
}
