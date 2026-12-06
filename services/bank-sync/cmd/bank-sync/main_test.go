package main

import (
	"context"
	"encoding/base64"
	"errors"
	"maps"
	"net"
	"net/http"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/lease"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/testenv"
)

const testKEK = "dGVzdC1vbmx5LWtleS1lbmNyeXB0aW9uLWtleS0zMmI="

func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	return l.Addr().String()
}

// setenv configures a service bound to free ports on a fresh database; extra overrides the defaults.
func setenv(t *testing.T, extra map[string]string) {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test")
	}
	env := map[string]string{
		"APP_ENV":              "test",
		"PRINCIPAL_PUBLIC_KEY": base64.StdEncoding.EncodeToString(make([]byte, 32)),
		"CRYPTO_KEK":           testKEK,
		"MONGO_URI":            mongotest.URI(t),
		"MONGO_DATABASE":       "bank_" + ids.New(),
		"HTTP_ADDR":            freeAddr(t),
		"METRICS_ADDR":         freeAddr(t),
	}
	maps.Copy(env, extra)
	for k, v := range env {
		t.Setenv(k, v)
	}
}

func TestRunRejectsBadSettings(t *testing.T) {
	cases := map[string]map[string]string{
		"config":    {"PRINCIPAL_PUBLIC_KEY": ""},
		"kek":       {"CRYPTO_KEK": "!!"},
		"principal": {"PRINCIPAL_PUBLIC_KEY": "not-a-key"},
		"provider": {"BANK_PROVIDERS": "enablebanking", "ENABLEBANKING_APP_ID": "app",
			"ENABLEBANKING_PRIVATE_KEY": "not-a-key"},
	}
	for name, extra := range cases {
		t.Run(name, func(t *testing.T) {
			setenv(t, extra)
			if err := run(); err == nil {
				t.Fatal("run succeeded")
			}
		})
	}
}

func TestRunServesUntilSignalled(t *testing.T) {
	setenv(t, nil)
	done := make(chan error, 1)
	go func() { done <- run() }()
	url := "http://" + os.Getenv("HTTP_ADDR") + "/healthz"
	client := &http.Client{Timeout: time.Second}
	deadline := time.After(time.Minute)
	for ready := false; !ready; {
		select {
		case err := <-done:
			t.Fatalf("run stopped early: %v", err)
		case <-deadline:
			t.Fatal("service not ready")
		default:
		}
		if resp, err := client.Get(url); err == nil {
			_ = resp.Body.Close()
			ready = resp.StatusCode == http.StatusOK
		}
	}
	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("run: %v", err)
		}
	case <-time.After(time.Minute):
		t.Fatal("run did not stop")
	}
}

func TestLoadKEK(t *testing.T) {
	ctx := t.Context()
	if _, err := loadKEK(ctx, cryptox.KEKSettings{Source: "env", EnvKey: testKEK}); err != nil {
		t.Fatalf("env: %v", err)
	}
	if _, err := loadKEK(ctx, cryptox.KEKSettings{Source: "env", EnvKey: "!!"}); err == nil {
		t.Fatal("bad env key accepted")
	}
	if _, err := loadKEK(ctx, cryptox.KEKSettings{Source: "barbican", BarbicanAuthURL: "http://" + freeAddr(t) + "/v3"}); err == nil {
		t.Fatal("unreachable barbican accepted")
	}
}

func TestEvery(t *testing.T) {
	_, db := mongotest.Start(t)
	for name, job := range map[string]func() (int, error){
		"imported": func() (int, error) { return 3, nil },
		"failed":   func() (int, error) { return 0, errors.New("down") },
	} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			runs := 0
			every(ctx, lease.New(db, name, time.Minute), time.Hour, testenv.Logger(), "done", func(context.Context) (int, error) {
				runs++
				cancel()
				return job()
			})
			if runs != 1 {
				t.Fatalf("job ran %d times", runs)
			}
		})
	}
}
