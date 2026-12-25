package apikey_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/apikey"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/kv"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/testutil"
)

const raw = "atl_ab12cd_s3cr3tS3cr3tS3cr3t"

func setup(t *testing.T) (*apikey.Authenticator, *testutil.Authz) {
	fake, rpc := testutil.StartAuthz(t)
	c, _ := testutil.Valkey(t)
	fake.SetKey(raw, &authzv1.AuthenticateAPIKeyResponse{KeyId: "01KEY", OwnerKind: "user", OwnerId: "u1"})
	return apikey.New(rpc, c, time.Minute, testkit.Logger()), fake
}

func TestAuthenticateAndCache(t *testing.T) {
	ctx := context.Background()
	a, fake := setup(t)
	p, k, err := a.Authenticate(ctx, raw, "192.0.2.1")
	if err != nil || p.Kind != principal.KindAPIKey || p.ID != "01KEY" || p.OwnerKind != principal.OwnerUser || p.OwnerID != "u1" || k.ID != "01KEY" {
		t.Fatalf("authenticate: %v %+v", err, p)
	}
	if _, _, err := a.Authenticate(ctx, raw, "192.0.2.1"); err != nil || fake.KeyCalls.Load() != 1 {
		t.Fatalf("cache miss: %v calls=%d", err, fake.KeyCalls.Load())
	}
	if err := a.Invalidate(ctx, "01KEY"); err != nil {
		t.Fatal(err)
	}
	_, _, _ = a.Authenticate(ctx, raw, "192.0.2.1")
	if fake.KeyCalls.Load() != 2 {
		t.Fatal("invalidate did not drop the cache")
	}
}

func TestErrors(t *testing.T) {
	ctx := context.Background()
	a, fake := setup(t)
	for _, bad := range []string{"", "atl_x", "nope_ab_cdefghijkl", "atl_ab_short"} {
		if _, _, err := a.Authenticate(ctx, bad, "192.0.2.1"); !errors.Is(err, apikey.ErrInvalid) {
			t.Fatalf("%q: %v", bad, err)
		}
	}
	if _, _, err := a.Authenticate(ctx, "atl_ab12cd_unknownunknown", "192.0.2.1"); !errors.Is(err, apikey.ErrInvalid) {
		t.Fatalf("unknown: %v", err)
	}
	fake.Fail.Store(true)
	if _, _, err := a.Authenticate(ctx, "atl_ab12cd_otherotherother", "192.0.2.1"); !errors.Is(err, apikey.ErrUnavailable) {
		t.Fatalf("unavailable: %v", err)
	}
	fake.Fail.Store(false)
	fake.SetKey("atl_ab12cd_emptyemptyempty", &authzv1.AuthenticateAPIKeyResponse{})
	if _, _, err := a.Authenticate(ctx, "atl_ab12cd_emptyemptyempty", "192.0.2.1"); !errors.Is(err, apikey.ErrInvalid) {
		t.Fatalf("empty id: %v", err)
	}
}

func TestExpiryAndCIDR(t *testing.T) {
	ctx := context.Background()
	a, fake := setup(t)
	now := time.Now()
	a.Now = func() time.Time { return now }
	fake.SetKey(raw, &authzv1.AuthenticateAPIKeyResponse{
		KeyId: "01K2", OwnerKind: "project", OwnerId: "p1",
		AllowedCidrs: []string{"10.0.0.0/8", "2001:db8::1", "bad"}, ExpiresAt: now.Add(time.Hour).Unix(),
	})
	for ip, want := range map[string]error{
		"10.1.2.3": nil, "::ffff:10.1.2.3": nil, "2001:db8::1": nil, "192.0.2.1": apikey.ErrIPNotAllowed, "garbage": apikey.ErrIPNotAllowed,
	} {
		if _, _, err := a.Authenticate(ctx, raw, ip); !errors.Is(err, want) && (want != nil || err != nil) {
			t.Fatalf("%s: %v", ip, err)
		}
	}
	a.Now = func() time.Time { return now.Add(2 * time.Hour) }
	if _, k, err := a.Authenticate(ctx, raw, "10.0.0.1"); !errors.Is(err, apikey.ErrExpired) || k.ID != "01K2" {
		t.Fatalf("expired: %v", err)
	}
}

func TestDegradedCache(t *testing.T) {
	fake, rpc := testutil.StartAuthz(t)
	fake.SetKey(raw, &authzv1.AuthenticateAPIKeyResponse{KeyId: "01KEY", OwnerKind: "user", OwnerId: "u1"})
	a := apikey.New(rpc, &kv.Client{}, time.Minute, testkit.Logger())
	if _, _, err := a.Authenticate(context.Background(), raw, "192.0.2.1"); err != nil {
		t.Fatalf("must work without valkey: %v", err)
	}
	if err := a.Invalidate(context.Background(), "x"); !errors.Is(err, kv.ErrUnavailable) {
		t.Fatal(err)
	}
	c, m := testutil.Valkey(t)
	a = apikey.New(rpc, c, time.Minute, testkit.Logger())
	_, _, _ = a.Authenticate(context.Background(), raw, "192.0.2.1")
	for _, k := range m.Keys() {
		if m.Exists(k) && k[:6] == "gw:ak:" {
			_ = m.Set(k, "{bad")
		}
	}
	if _, _, err := a.Authenticate(context.Background(), raw, "192.0.2.1"); err != nil {
		t.Fatalf("corrupt cache: %v", err)
	}
	m.Close()
	if _, _, err := a.Authenticate(context.Background(), raw, "192.0.2.1"); err != nil {
		t.Fatalf("valkey down: %v", err)
	}
	if err := a.Invalidate(context.Background(), "x"); err == nil {
		t.Fatal("invalidate with valkey down")
	}
}

func event(t *testing.T, typ, subject string, data any) cloudevent.Event {
	e, err := cloudevent.New(context.Background(), "authz", typ, subject, data)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestHandleEvent(t *testing.T) {
	ctx := context.Background()
	a, fake := setup(t)
	_, _, _ = a.Authenticate(ctx, raw, "192.0.2.1")
	for _, rec := range []cloudevent.Event{
		event(t, "authz.apikey.created", "", map[string]string{"key_id": "01KEY"}),
		event(t, "authz.apikey.revoked", "", map[string]string{}),
	} {
		if err := a.HandleEvent(ctx, rec); err != nil {
			t.Fatal(err)
		}
	}
	_, _, _ = a.Authenticate(ctx, raw, "192.0.2.1")
	if fake.KeyCalls.Load() != 1 {
		t.Fatal("cache dropped by unrelated event")
	}
	recs := map[string]cloudevent.Event{
		"authz.apikey.revoked":   event(t, "authz.apikey.revoked", "", map[string]string{"key_id": "01KEY"}),
		"authz.apikey.rotated":   event(t, "authz.apikey.rotated", "", map[string]string{"id": "01KEY"}),
		"authz.apikey.suspended": event(t, "authz.apikey.suspended", "01KEY", map[string]string{"key_id": "01KEY"}),
		"authz.apikey.resumed":   event(t, "authz.apikey.resumed", "01KEY", map[string]string{"key_id": "01KEY"}),
		"authz.apikey.deleted":   event(t, "authz.apikey.deleted", "01KEY", map[string]string{}),
	}
	for typ, rec := range recs {
		if err := a.HandleEvent(ctx, rec); err != nil {
			t.Fatal(err)
		}
		before := fake.KeyCalls.Load()
		_, _, _ = a.Authenticate(ctx, raw, "192.0.2.1")
		if fake.KeyCalls.Load() != before+1 {
			t.Fatalf("%s did not invalidate", typ)
		}
	}
	b := apikey.New(nil, &kv.Client{}, time.Minute, testkit.Logger())
	if err := b.HandleEvent(ctx, event(t, "authz.apikey.deleted", "", map[string]string{"key_id": "01KEY"})); err != nil {
		t.Fatal(err)
	}
}
