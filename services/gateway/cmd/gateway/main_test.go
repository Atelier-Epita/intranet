package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"

	"github.com/Atelier-Epita/intranet/services/gateway/internal/api"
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

// setEnv configures a development gateway on in-memory Valkey and returns its HTTP address.
func setEnv(t *testing.T) string {
	t.Helper()
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	valkey := miniredis.RunT(t).Addr()
	addrs := freeAddrs(t, 2)
	for k, v := range map[string]string{
		"APP_ENV": "development", "HTTP_ADDR": addrs[0], "METRICS_ADDR": addrs[1],
		"VALKEY_ADDR": valkey, "KAFKA_BROKERS": "127.0.0.1:1",
		"PRINCIPAL_SIGNING_KEY": base64.StdEncoding.EncodeToString(key.Seed()),
		"AUTH_DEV_LOGIN":        "true", "OIDC_ISSUER_URL": "http://127.0.0.1:1/realms/atelier",
	} {
		t.Setenv(k, v)
	}
	return addrs[0]
}

func TestRunErrors(t *testing.T) {
	for name, env := range map[string]map[string]string{
		"missing signing key": {"PRINCIPAL_SIGNING_KEY": ""},
		"invalid signing key": {"PRINCIPAL_SIGNING_KEY": "not-a-key"},
		"invalid proxies":     {"TRUSTED_PROXIES": "not-a-cidr"},
	} {
		t.Run(name, func(t *testing.T) {
			setEnv(t)
			for k, v := range env {
				t.Setenv(k, v)
			}
			if err := run(context.Background()); err == nil {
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

	waitListening(t, done, "http://"+addr+"/healthz")
	res, err := http.Get("http://" + addr + "/v1/auth/config") //nolint:noctx // test probe
	if err != nil {
		t.Fatal(err)
	}
	var c api.AuthConfig
	err = json.NewDecoder(res.Body).Decode(&c)
	_ = res.Body.Close()
	if err != nil || !c.DevLogin || !c.OIDC {
		t.Fatalf("auth config: %v %+v", err, c)
	}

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

// waitListening polls url until it answers 200, failing if run returns first or a minute passes.
func waitListening(t *testing.T, done <-chan error, url string) {
	t.Helper()
	deadline := time.After(time.Minute)
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case err := <-done:
			t.Fatalf("run returned early: %v", err)
		case <-deadline:
			t.Fatal("server not listening")
		case <-tick.C:
			res, err := http.Get(url) //nolint:noctx // test probe
			if err != nil {
				continue
			}
			_ = res.Body.Close()
			if res.StatusCode != http.StatusOK {
				t.Fatalf("%s: %d", url, res.StatusCode)
			}
			return
		}
	}
}
