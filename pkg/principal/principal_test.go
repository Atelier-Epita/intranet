package principal

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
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

// TestBearer: the marker survives signature and is absent from the tokens of sessions, as in older ones.
func TestBearer(t *testing.T) {
	s, v := newPair(t)
	for _, bearer := range []bool{true, false} {
		tok, err := s.Sign(Principal{ID: "u1", Kind: KindUser, Bearer: bearer})
		if err != nil {
			t.Fatal(err)
		}
		if out, err := v.Verify(tok); err != nil || out.Bearer != bearer {
			t.Errorf("bearer %v: %+v %v", bearer, out, err)
		}
		b, _ := json.Marshal(Principal{ID: "u1", Kind: KindUser, Bearer: bearer})
		if strings.Contains(string(b), "bearer") != bearer {
			t.Errorf("claims %s", b)
		}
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

func TestSignerKeyFormats(t *testing.T) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	s, err := NewSigner(base64.StdEncoding.EncodeToString(priv))
	if err != nil {
		t.Fatalf("full private key: %v", err)
	}
	if want := base64.StdEncoding.EncodeToString(priv.Public().(ed25519.PublicKey)); s.PublicKey() != want {
		t.Errorf("PublicKey() = %s, want %s", s.PublicKey(), want)
	}
	if _, err := NewSigner("%%"); err == nil {
		t.Error("accepted invalid base64")
	}
}

func TestVerifyAnonymous(t *testing.T) {
	s, v := newPair(t)
	tok, err := s.Sign(Anonymous("10.0.0.1", "rid"))
	if err != nil {
		t.Fatal(err)
	}
	p, err := v.Verify(tok)
	if err != nil || p.Authenticated() || p.IP != "10.0.0.1" || p.RequestID != "rid" {
		t.Fatalf("Verify(anonymous) = %+v, %v", p, err)
	}
}

func TestClaims(t *testing.T) {
	now := time.Now()
	c := claims{Principal: Principal{ID: "u1"}, IssuedAt: jwt.NewNumericDate(now)}
	if sub, _ := c.GetSubject(); sub != "u1" {
		t.Errorf("GetSubject() = %q", sub)
	}
	if iat, _ := c.GetIssuedAt(); !iat.Equal(c.IssuedAt.Time) {
		t.Errorf("GetIssuedAt() = %v", iat)
	}
}

func TestToken(t *testing.T) {
	if got := TokenFromContext(WithToken(context.Background(), "tok")); got != "tok" {
		t.Errorf("TokenFromContext = %q", got)
	}
	if got := TokenFromContext(context.Background()); got != "" {
		t.Errorf("TokenFromContext(empty) = %q", got)
	}
}

func TestHelpers(t *testing.T) {
	ctx := WithContext(context.Background(), Principal{ID: "k", Kind: KindAPIKey, OwnerKind: OwnerUser, OwnerID: "u"})
	p := FromContext(ctx)
	if !p.Authenticated() || p.UserID() != "u" || p.SessionUserID() != "" {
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
	if u.UserID() != "u" || u.SessionUserID() != "u" {
		t.Fatal("user principal is its own user")
	}
	if (Principal{ID: "p", Kind: KindAPIKey, OwnerKind: OwnerProject}).UserID() != "" {
		t.Fatal("project key has no user")
	}
}

func TestServiceContext(t *testing.T) {
	admin := Principal{ID: "u", Kind: KindUser, AdminMode: true, IP: "::1", RequestID: "r"}
	if p := FromContext(ServiceContext(WithContext(context.Background(), admin), "svc")); p != (Principal{ID: "svc", Kind: KindService, RequestID: "r"}) {
		t.Fatalf("principal %+v", p)
	}
}
