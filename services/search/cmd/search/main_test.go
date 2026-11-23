package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/kafkax/kafkatest"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/services/search/internal/testenv"
)

func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	return l.Addr().String()
}

func TestRunConfigError(t *testing.T) {
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "")
	t.Setenv("PRINCIPAL_SIGNING_KEY", "")
	if err := run(context.Background()); err == nil {
		t.Fatal("missing configuration must fail")
	}
}

func TestRun(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	addr := freeAddr(t)
	for k, v := range map[string]string{
		"APP_ENV":                "test",
		"HTTP_ADDR":              addr,
		"METRICS_ADDR":           freeAddr(t),
		"KAFKA_BROKERS":          strings.Join(kafkatest.Start(t), ","),
		"PRINCIPAL_PUBLIC_KEY":   base64.StdEncoding.EncodeToString(pub),
		"PRINCIPAL_SIGNING_KEY":  base64.StdEncoding.EncodeToString(priv),
		"MONGO_URI":              mongotest.URI(t),
		"MONGO_DATABASE":         "search_test",
		"OPENSEARCH_URL":         testenv.OpenSearch(t),
		"REINDEX_CHECK_INTERVAL": "1h",
	} {
		t.Setenv(k, v)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- run(ctx) }()

	if code := waitReady(t, done, "http://"+addr+"/readyz"); code != http.StatusOK {
		t.Fatalf("readyz: %d", code)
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

func waitReady(t *testing.T, done <-chan error, url string) int {
	t.Helper()
	deadline := time.After(time.Minute)
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case err := <-done:
			t.Fatalf("run stopped before ready: %v", err)
		case <-deadline:
			t.Fatal("server did not become ready")
		case <-tick.C:
			resp, err := http.Get(url)
			if err != nil {
				continue
			}
			code := resp.StatusCode
			_ = resp.Body.Close()
			if code == http.StatusOK {
				return code
			}
		}
	}
}
