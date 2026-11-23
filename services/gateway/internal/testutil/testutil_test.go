package testutil_test

import (
	"context"
	"errors"
	"testing"

	"connectrpc.com/connect"

	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/testutil"
)

func TestValkey(t *testing.T) {
	c, _ := testutil.Valkey(t)
	if err := c.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestRealValkey(t *testing.T) {
	if err := testutil.RealValkey(t).Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestAuthz(t *testing.T) {
	ctx := context.Background()
	fake, rpc := testutil.StartAuthz(t)
	fake.Permissions, fake.CanAdminMode = []string{"a.b.c"}, true
	res, err := rpc.EffectivePermissions(ctx, connect.NewRequest(&authzv1.EffectivePermissionsRequest{PrincipalToken: "tok"}))
	if err != nil || len(res.Msg.GetPermissions()) != 1 || !res.Msg.GetCanAdminMode() || fake.LastToken != "tok" {
		t.Fatalf("permissions: %v %+v", err, res)
	}

	key := func(raw string) (*connect.Response[authzv1.AuthenticateAPIKeyResponse], error) {
		return rpc.AuthenticateAPIKey(ctx, connect.NewRequest(&authzv1.AuthenticateAPIKeyRequest{Key: raw}))
	}
	if _, err := key("unknown"); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("unknown key: %v", err)
	}
	fake.SetKey("k", &authzv1.AuthenticateAPIKeyResponse{KeyId: "01K"})
	if res, err := key("k"); err != nil || res.Msg.GetKeyId() != "01K" {
		t.Fatalf("known key: %v", err)
	}

	fake.Fail.Store(true)
	if _, err := key("k"); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("failing key: %v", err)
	}
	if _, err := rpc.EffectivePermissions(ctx, connect.NewRequest(&authzv1.EffectivePermissionsRequest{})); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("failing permissions: %v", err)
	}
	if fake.KeyCalls.Load() != 3 {
		t.Fatalf("key calls: %d", fake.KeyCalls.Load())
	}
}

func TestPublisher(t *testing.T) {
	p := &testutil.Publisher{}
	if err := p.Publish(context.Background(), []outbox.Message{{Topic: "a"}, {Topic: "b"}, {Topic: "a"}}); err != nil {
		t.Fatal(err)
	}
	if len(p.Messages("a")) != 2 || len(p.Messages("b")) != 1 {
		t.Fatalf("messages: %v %v", p.Messages("a"), p.Messages("b"))
	}
	p.Err = errors.New("down")
	if err := p.Publish(context.Background(), []outbox.Message{{Topic: "a"}}); !errors.Is(err, p.Err) || len(p.Messages("a")) != 2 {
		t.Fatalf("failing publish: %v", err)
	}
}

func TestRecorder(t *testing.T) {
	if testutil.NewRecorder().CloseNotify() == nil || testutil.Log() == nil {
		t.Fatal("nil recorder channel or logger")
	}
}
