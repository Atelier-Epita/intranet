package cryptox

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
)

func newKEK(t *testing.T) *AESKEK {
	key := make([]byte, 32)
	_, _ = rand.Read(key)
	k, err := NewAESKEKFromBase64(base64.StdEncoding.EncodeToString(key))
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestKEK(t *testing.T) {
	k := newKEK(t)
	w, err := k.Wrap([]byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := k.Unwrap(w); err != nil || string(got) != "secret" {
		t.Fatalf("unwrap: %q %v", got, err)
	}
	if _, err := newKEK(t).Unwrap(w); !errors.Is(err, ErrCorrupted) {
		t.Fatal("foreign KEK must fail")
	}
	if _, err := k.Unwrap([]byte{1}); !errors.Is(err, ErrCorrupted) {
		t.Fatal("short input must fail")
	}
	if _, err := NewAESKEK([]byte("short")); err == nil {
		t.Fatal("short key accepted")
	}
	if _, err := NewAESKEKFromBase64("%%"); err == nil {
		t.Fatal("bad base64 accepted")
	}
	if k.ID() == "" {
		t.Fatal("empty id")
	}
}

func TestKeyring(t *testing.T) {
	_, db := mongotest.Start(t)
	ctx := context.Background()
	kr := NewKeyring(db, newKEK(t))

	sealed, err := kr.SealString(ctx, "u1", "Jeanne Dupont")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := kr.OpenString(ctx, "u1", sealed); err != nil || got != "Jeanne Dupont" {
		t.Fatalf("open: %q %v", got, err)
	}
	// Another keyring instance (no cache) reads the stored key.
	kr2 := &Keyring{coll: kr.coll, kek: kr.kek, cache: map[string]cached{}}
	if got, err := kr2.OpenString(ctx, "u1", sealed); err != nil || got != "Jeanne Dupont" {
		t.Fatalf("open from store: %q %v", got, err)
	}
	// Ciphertext is bound to its subject.
	if _, err := kr.SealString(ctx, "u2", "x"); err != nil {
		t.Fatal(err)
	}
	if _, err := kr.OpenString(ctx, "u2", sealed); !errors.Is(err, ErrCorrupted) {
		t.Fatalf("cross-subject open: %v", err)
	}
	if s, _ := kr.SealString(ctx, "u1", ""); s != "" {
		t.Fatal("empty must stay empty")
	}
	if s, _ := kr.OpenString(ctx, "u1", ""); s != "" {
		t.Fatal("empty must stay empty")
	}
	if _, err := kr.Open(ctx, "u1", "nope"); !errors.Is(err, ErrCorrupted) {
		t.Fatal("missing prefix")
	}
	if _, err := kr.Open(ctx, "u1", "v1:%%"); !errors.Is(err, ErrCorrupted) {
		t.Fatal("bad base64")
	}
	if err := kr.Shred(ctx, "u1"); err != nil {
		t.Fatal(err)
	}
	if err := kr2.Shred(ctx, "u1"); err != nil {
		t.Fatal(err)
	}
	if _, err := kr2.OpenString(ctx, "u1", sealed); !errors.Is(err, ErrShredded) {
		t.Fatalf("after shred: %v", err)
	}
}
