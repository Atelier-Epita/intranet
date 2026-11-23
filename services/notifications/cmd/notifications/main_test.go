package main

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/lease"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/testenv"
)

func TestRunFailsWithoutRequiredConfiguration(t *testing.T) {
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "")
	if err := run(); err == nil {
		t.Fatal("run() without PRINCIPAL_PUBLIC_KEY succeeded")
	}
}

func TestLoadKEK(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		valid bool
	}{
		{"32-byte base64 key", "dGVzdC1vbmx5LWtleS1lbmNyeXB0aW9uLWtleS0zMmI=", true},
		{"short key", "c2hvcnQ=", false},
		{"not base64", "%%%", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := loadKEK(context.Background(), cryptox.KEKSettings{Source: "env", EnvKey: tt.key})
			if (err == nil) != tt.valid {
				t.Fatalf("loadKEK() = %v, valid %v", err, tt.valid)
			}
		})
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
			return 2, nil
		})
	if calls != 1 {
		t.Fatalf("job ran %d times, want 1", calls)
	}
}
