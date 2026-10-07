package principal

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"testing"
	"time"
)

func newPair(t *testing.T) (*Signer, *Verifier) {
	t.Helper()
	seed := make([]byte, ed25519.SeedSize)
	_, _ = rand.Read(seed)
	s, err := NewSigner(base64.StdEncoding.EncodeToString(seed))
	if err != nil {
		t.Fatal(err)
	}
	v, err := NewVerifier(s.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	return s, v
}

func TestSignVerify(t *testing.T) {
	s, v := newPair(t)
	in := Principal{ID: "u1", Kind: KindUser, AdminMode: true, ACR: "passkey", AuthTime: time.Now().Truncate(time.Second)}
	tok, err := s.Sign(in)
	if err != nil {
		t.Fatal(err)
	}
	out, err := v.Verify(tok)
	if err != nil {
		t.Fatal(err)
	}
	if out.ID != "u1" || !out.AdminMode || !out.AuthTime.Equal(in.AuthTime) {
		t.Fatalf("got %+v", out)
	}
}

func TestVerifyRejects(t *testing.T) {
	s, v := newPair(t)
	other, _ := newPair(t)

	bad, _ := other.Sign(Principal{ID: "u", Kind: KindUser})
	if _, err := v.Verify(bad); err == nil {
		t.Error("accepted foreign signature")
	}
	s.now = func() time.Time { return time.Now().Add(-time.Hour) }
	expired, _ := s.Sign(Principal{ID: "u", Kind: KindUser})
	if _, err := v.Verify(expired); err == nil {
		t.Error("accepted expired token")
	}
	s.now = time.Now
	noSub, _ := s.Sign(Principal{Kind: KindUser})
	if _, err := v.Verify(noSub); err == nil {
		t.Error("accepted token without subject")
	}
	weird, _ := s.Sign(Principal{ID: "x", Kind: "root"})
	if _, err := v.Verify(weird); err == nil {
		t.Error("accepted unknown kind")
	}
	if _, err := NewVerifier("short"); err == nil {
		t.Error("accepted bad public key")
	}
	if _, err := NewSigner(base64.StdEncoding.EncodeToString([]byte("short"))); err == nil {
		t.Error("accepted bad private key")
	}
}

func TestHelpers(t *testing.T) {
	ctx := WithContext(context.Background(), Principal{ID: "k", Kind: KindAPIKey, OwnerKind: OwnerUser, OwnerID: "u"})
	p := FromContext(ctx)
	if !p.Authenticated() || p.UserID() != "u" {
		t.Fatalf("api key principal %+v", p)
	}
	if FromContext(context.Background()).Authenticated() {
		t.Fatal("empty context authenticated")
	}
	now := time.Now()
	u := Principal{ID: "u", Kind: KindUser, ACR: "passkey", AuthTime: now.Add(-time.Minute)}
	if !u.SteppedUp("passkey", 5*time.Minute, now) || u.SteppedUp("passkey", time.Second, now) {
		t.Fatal("step-up check")
	}
	if (Principal{ID: "p", Kind: KindAPIKey, OwnerKind: OwnerProject}).UserID() != "" {
		t.Fatal("project key has no user")
	}
}
