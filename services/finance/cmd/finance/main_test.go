package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
)

// freeAddrs returns n distinct loopback addresses with currently free ports.
func freeAddrs(t *testing.T, n int) []string {
	t.Helper()
	out := make([]string, n)
	for i := range out {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = l.Close() }()
		out[i] = l.Addr().String()
	}
	return out
}

// setEnv configures a development finance service on the shared test MongoDB.
func setEnv(t *testing.T) string {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	addrs := freeAddrs(t, 2)
	for k, v := range map[string]string{
		"APP_ENV": "development", "HTTP_ADDR": addrs[0], "METRICS_ADDR": addrs[1],
		"MONGO_URI": mongotest.URI(t), "MONGO_DATABASE": "finance_main_test", "KAFKA_BROKERS": "127.0.0.1:1",
		"PRINCIPAL_PUBLIC_KEY":  base64.StdEncoding.EncodeToString(pub),
		"PRINCIPAL_SIGNING_KEY": base64.StdEncoding.EncodeToString(priv.Seed()),
		"CRYPTO_KEK":            base64.StdEncoding.EncodeToString(make([]byte, 32)),
		"FINANCE_JOB_INTERVAL":  "50ms",
	} {
		t.Setenv(k, v)
	}
	return addrs[0]
}

func TestRunErrors(t *testing.T) {
	for name, env := range map[string]map[string]string{
		"missing config":      {"PRINCIPAL_PUBLIC_KEY": ""},
		"invalid public key":  {"PRINCIPAL_PUBLIC_KEY": "bad"},
		"invalid signing key": {"PRINCIPAL_SIGNING_KEY": "bad"},
		"invalid kek":         {"CRYPTO_KEK": "bad"},
		"unreachable mongo":   {"MONGO_URI": "mongodb://127.0.0.1:1/?serverSelectionTimeoutMS=200"},
	} {
		t.Run(name, func(t *testing.T) {
			setEnv(t)
			for k, v := range env {
				t.Setenv(k, v)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			if err := run(ctx); err == nil {
				t.Fatal("run must fail")
			}
		})
	}
}

func TestRun(t *testing.T) {
	addr := setEnv(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- run(ctx) }()

	deadline := time.After(time.Minute)
	for ready := false; !ready; {
		select {
		case err := <-done:
			t.Fatalf("run returned early: %v", err)
		case <-deadline:
			t.Fatal("server not listening")
		case <-time.After(50 * time.Millisecond):
			if res, err := http.Get("http://" + addr + "/healthz"); err == nil { //nolint:noctx // test probe
				_ = res.Body.Close()
				ready = res.StatusCode == http.StatusOK
			}
		}
	}
	time.Sleep(200 * time.Millisecond) // let the background jobs tick
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("shutdown: %v", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("run did not stop")
	}
}

func TestLoadKEK(t *testing.T) {
	if _, err := loadKEK(context.Background(), cryptox.KEKSettings{Source: "env", EnvKey: base64.StdEncoding.EncodeToString(make([]byte, 32))}); err != nil {
		t.Fatal(err)
	}
	if _, err := loadKEK(context.Background(), cryptox.KEKSettings{Source: "env", EnvKey: "bad"}); err == nil {
		t.Fatal("invalid key")
	}
	if _, err := loadKEK(context.Background(), cryptox.KEKSettings{Source: "barbican", BarbicanAuthURL: "http://127.0.0.1:1"}); err == nil {
		t.Fatal("barbican unreachable")
	}
}
