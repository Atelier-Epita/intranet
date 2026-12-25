package cryptox

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/config"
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

func TestLoadKEKSettings(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    KEKSettings
		wantErr bool
	}{
		{name: "env default", env: map[string]string{"CRYPTO_KEK": "k"}, want: KEKSettings{Source: "env", EnvKey: "k"}},
		{name: "env missing key", wantErr: true, want: KEKSettings{Source: "env"}},
		{
			name: "barbican",
			env: map[string]string{
				"CRYPTO_KEK_SOURCE": "barbican", "OS_AUTH_URL": "http://ks", "OS_APPLICATION_CREDENTIAL_ID": "id",
				"OS_APPLICATION_CREDENTIAL_SECRET": "s", "OS_REGION_NAME": "r", "CRYPTO_KEK_BARBICAN_SECRET_ID": "sid",
				"CRYPTO_KEK_BARBICAN_DECRYPT_SECRET_IDS": "old",
			},
			want: KEKSettings{Source: "barbican", BarbicanAuthURL: "http://ks", BarbicanCredID: "id",
				BarbicanSecret: "s", BarbicanRegion: "r", BarbicanSecretID: "sid", Decrypt: "old"},
		},
		{name: "rotation", env: map[string]string{"CRYPTO_KEK": "k", "CRYPTO_KEK_DECRYPT": "a, b"},
			want: KEKSettings{Source: "env", EnvKey: "k", Decrypt: "a, b"}},
		{name: "barbican missing credentials", env: map[string]string{"CRYPTO_KEK_SOURCE": "barbican"},
			want: KEKSettings{Source: "barbican"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, k := range []string{"CRYPTO_KEK_SOURCE", "CRYPTO_KEK", "OS_AUTH_URL", "OS_APPLICATION_CREDENTIAL_ID",
				"OS_APPLICATION_CREDENTIAL_SECRET", "OS_REGION_NAME", "CRYPTO_KEK_BARBICAN_SECRET_ID",
				"CRYPTO_KEK_DECRYPT", "CRYPTO_KEK_BARBICAN_DECRYPT_SECRET_IDS"} {
				t.Setenv(k, tt.env[k])
			}
			var l config.Loader
			if got := LoadKEKSettings(&l); got != tt.want {
				t.Errorf("LoadKEKSettings() = %+v, want %+v", got, tt.want)
			}
			if (l.Err() != nil) != tt.wantErr {
				t.Errorf("Err() = %v, wantErr %v", l.Err(), tt.wantErr)
			}
		})
	}
}

// failingKEK refuses to wrap or unwrap.
type failingKEK struct{}

func (failingKEK) ID() string                    { return "failing" }
func (failingKEK) Wrap([]byte) ([]byte, error)   { return nil, errKEK }
func (failingKEK) Unwrap([]byte) ([]byte, error) { return nil, errKEK }

var errKEK = errors.New("kek unavailable")

func TestKeyringFailures(t *testing.T) {
	_, db := mongotest.Start(t)
	ctx := context.Background()
	good := NewKeyring(db, newKEK(t))
	sealed, err := good.SealString(ctx, "u1", "x")
	if err != nil {
		t.Fatal(err)
	}
	bad := NewKeyring(db, failingKEK{})
	if _, err := bad.SealString(ctx, "u-new", "x"); !errors.Is(err, errKEK) {
		t.Errorf("Seal with failing Wrap = %v", err)
	}
	if _, err := bad.OpenString(ctx, "u1", sealed); !errors.Is(err, errKEK) {
		t.Errorf("Open with failing Unwrap = %v", err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := bad.Seal(canceled, "u2", []byte("x")); !errors.Is(err, context.Canceled) {
		t.Errorf("Seal with canceled context = %v", err)
	}
	if err := bad.Shred(canceled, "u1"); !errors.Is(err, context.Canceled) {
		t.Errorf("Shred with canceled context = %v", err)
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
