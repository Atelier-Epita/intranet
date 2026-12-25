package cryptox

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
)

func TestRotation(t *testing.T) {
	_, db := mongotest.Start(t)
	ctx := context.Background()
	former, active := newKEK(t), newKEK(t)
	before := NewKeyring(db, former)
	sealed, err := before.SealString(ctx, "u1", "Jeanne")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := before.SealString(ctx, "gone", "x"); err != nil {
		t.Fatal(err)
	}
	if _, err := NewKeyring(db, active).Rewrap(ctx); !errors.Is(err, ErrCorrupted) {
		t.Fatalf("rewrap without the former KEK: %v", err)
	}

	during := NewKeyring(db, active.WithDecryptOnly(former))
	if got, err := during.OpenString(ctx, "u1", sealed); err != nil || got != "Jeanne" {
		t.Fatalf("former KEK not used: %q %v", got, err)
	}
	created, err := during.SealString(ctx, "u2", "Paul")
	if err != nil {
		t.Fatal(err)
	}
	if err := during.Shred(ctx, "gone"); err != nil {
		t.Fatal(err)
	}
	if n, err := during.Rewrap(ctx); err != nil || n != 1 {
		t.Fatalf("rewrap: %d %v", n, err)
	}
	if n, err := during.Rewrap(ctx); err != nil || n != 0 {
		t.Fatalf("second rewrap: %d %v", n, err)
	}

	after := NewKeyring(db, active)
	for subject, v := range map[string][2]string{"u1": {sealed, "Jeanne"}, "u2": {created, "Paul"}} {
		if got, err := after.OpenString(ctx, subject, v[0]); err != nil || got != v[1] {
			t.Errorf("%s with the active KEK alone: %q %v", subject, got, err)
		}
	}
	if _, err := NewKeyring(db, former).OpenString(ctx, "u1", sealed); !errors.Is(err, ErrCorrupted) {
		t.Errorf("the former KEK still opens: %v", err)
	}
	if n, _ := db.Collection("data_keys").CountDocuments(ctx, bson.D{}); n != 2 {
		t.Errorf("%d keys, the shredded one must not come back", n)
	}
}

func TestFieldBinding(t *testing.T) {
	_, db := mongotest.Start(t)
	ctx := context.Background()
	kr := NewKeyring(db, newKEK(t))
	phone, err := kr.SealField(ctx, "u1", "phone", "0600000000")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := kr.OpenField(ctx, "u1", "phone", phone); err != nil || got != "0600000000" {
		t.Fatalf("open: %q %v", got, err)
	}
	if _, err := kr.OpenField(ctx, "u1", "email", phone); !errors.Is(err, ErrCorrupted) {
		t.Errorf("moved to another field: %v", err)
	}
	for _, v := range []string{phone, strings.Replace(phone, fieldPrefix, sealedPrefix, 1)} {
		if _, err := kr.OpenString(ctx, "u1", v); !errors.Is(err, ErrCorrupted) {
			t.Errorf("opened without its field: %v", err)
		}
	}
	old, err := kr.SealString(ctx, "u1", "0700000000")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := kr.OpenField(ctx, "u1", "phone", old); err != nil || got != "0700000000" {
		t.Errorf("value sealed before the field binding: %q %v", got, err)
	}
	if s, err := kr.SealField(ctx, "u1", "phone", ""); s != "" || err != nil {
		t.Errorf("empty must stay empty: %q %v", s, err)
	}
	if s, err := kr.OpenField(ctx, "u1", "phone", ""); s != "" || err != nil {
		t.Errorf("empty must stay empty: %q %v", s, err)
	}
}

// TestShredReachesOtherReplicas: another keyring forgets a shredded key once its cache expired.
func TestShredReachesOtherReplicas(t *testing.T) {
	if cacheTTL > 30*time.Second {
		t.Errorf("cacheTTL = %v: a shredded key stays usable too long", cacheTTL)
	}
	_, db := mongotest.Start(t)
	ctx := context.Background()
	kek := newKEK(t)
	a, b := NewKeyring(db, kek), NewKeyring(db, kek)
	sealed, err := a.SealString(ctx, "u1", "x")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.OpenString(ctx, "u1", sealed); err != nil {
		t.Fatal(err)
	}
	if err := a.Shred(ctx, "u1"); err != nil {
		t.Fatal(err)
	}
	expired := b.cache["u1"]
	expired.expires = time.Now().Add(-time.Second)
	b.cache["u1"] = expired
	if _, err := b.OpenString(ctx, "u1", sealed); !errors.Is(err, ErrShredded) {
		t.Errorf("after the cache expired: %v", err)
	}
	if _, err := b.SealString(ctx, "u2", "x"); err != nil {
		t.Fatal(err)
	}
	if _, kept := b.cache["u1"]; kept {
		t.Error("expired key still in memory")
	}
}
