package main

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/lease"
	"github.com/Atelier-Epita/intranet/services/devices/internal/config"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/testenv"
)

const testKEK = "dGVzdC1vbmx5LWtleS1lbmNyeXB0aW9uLWtleS0zMmI="

func TestRunFailsWithoutRequiredConfiguration(t *testing.T) {
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "")
	if err := run(); err == nil {
		t.Fatal("run() without PRINCIPAL_PUBLIC_KEY succeeded")
	}
}

func TestLoadKEK(t *testing.T) {
	if _, err := loadKEK(context.Background(), cryptox.KEKSettings{Source: "env", EnvKey: testKEK}); err != nil {
		t.Fatal(err)
	}
	if _, err := loadKEK(context.Background(), cryptox.KEKSettings{Source: "env", EnvKey: "short"}); err == nil {
		t.Fatal("an invalid env KEK was accepted")
	}
}

func TestMaintainMarksSilentDevicesOffline(t *testing.T) {
	e := testenv.New(t)
	// The testenv clock is in the past: the heartbeat is stale for the wired services (real time).
	d := e.Online(t, model.KindRaspberryPi, "paris")
	kek, err := loadKEK(context.Background(), cryptox.KEKSettings{EnvKey: testKEK})
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{OfflineAfter: time.Minute, AckTimeout: time.Minute, MaxAttempts: 2, RunTimeout: time.Hour,
		HTTPTimeout: time.Second}
	svc := wire(cfg, e.Store, cryptox.NewKeyring(e.Store.DB, kek), nil, testenv.Logger())

	n, err := svc.maintain(testenv.Service())
	if err != nil || n != 1 {
		t.Fatalf("maintain() = %d, %v; want 1 device marked offline", n, err)
	}
	if got := e.Reload(t, d.ID).Status; got != model.StatusOffline {
		t.Fatalf("status = %q, want offline", got)
	}
	if n, err := svc.maintain(testenv.Service()); err != nil || n != 0 {
		t.Fatalf("second maintain() = %d, %v; want nothing to do", n, err)
	}
}

func TestEveryRunsJobUnderLeaseUntilCancelled(t *testing.T) {
	e := testenv.New(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	every(ctx, lease.New(e.Store.DB, "test", time.Minute), time.Hour, testenv.Logger(), "test job",
		func(context.Context) (int, error) {
			calls++
			cancel()
			return 3, nil
		})
	if calls != 1 {
		t.Fatalf("job ran %d times, want 1", calls)
	}
}
