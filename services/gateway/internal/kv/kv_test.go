package kv_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"

	"github.com/Atelier-Epita/intranet/services/gateway/internal/kv"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/testutil"
)

func TestUnavailable(t *testing.T) {
	var c kv.Client
	if _, err := c.Get(); !errors.Is(err, kv.ErrUnavailable) {
		t.Fatal(err)
	}
	if err := c.Ping(context.Background()); !errors.Is(err, kv.ErrUnavailable) {
		t.Fatal(err)
	}
	c.Close()
}

func TestNewAndPing(t *testing.T) {
	c, _ := testutil.Valkey(t)
	if err := c.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestConnectRetries(t *testing.T) {
	kv.RetryInterval = 20 * time.Millisecond
	m := miniredis.NewMiniRedis()
	if err := m.Start(); err != nil {
		t.Fatal(err)
	}
	addr := m.Addr()
	m.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := kv.Connect(ctx, kv.Options{Addr: addr}, testutil.Log())
	defer c.Close()
	if _, err := c.Get(); err == nil {
		t.Fatal("expected unavailable")
	}
	m2 := miniredis.NewMiniRedis()
	if err := m2.StartAddr(addr); err != nil {
		t.Skipf("cannot reuse address: %v", err)
	}
	defer m2.Close()
	deadline := time.Now().Add(5 * time.Second)
	for c.Ping(ctx) != nil {
		if time.Now().After(deadline) {
			t.Fatal("never reconnected")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestConnectImmediate(t *testing.T) {
	m := miniredis.RunT(t)
	c := kv.Connect(context.Background(), kv.Options{Addr: m.Addr()}, testutil.Log())
	defer c.Close()
	if err := c.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
}
