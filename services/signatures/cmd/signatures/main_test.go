package main

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

// The service must start with its required settings only, and stop when asked to.
func TestRun(t *testing.T) {
	key := base64.StdEncoding.EncodeToString(make([]byte, ed25519.SeedSize))
	signer, err := principal.NewSigner(key)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range map[string]string{
		"APP_ENV": "test", "LOG_LEVEL": "error", "HTTP_ADDR": "127.0.0.1:0", "METRICS_ADDR": "127.0.0.1:0",
		"MONGO_URI": mongotest.URI(t), "MONGO_DATABASE": "test_" + ids.New(), "KAFKA_BROKERS": "127.0.0.1:1",
		"PRINCIPAL_PUBLIC_KEY": signer.PublicKey(), "PRINCIPAL_SIGNING_KEY": key,
		"DOCUMENSO_API_TOKEN": "api_x", "DOCUMENSO_WEBHOOK_SECRET": "0123456789abcdef01234567",
	} {
		t.Setenv(k, v)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	if err := run(ctx); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	t.Setenv("PRINCIPAL_SIGNING_KEY", "%%%")
	if err := run(t.Context()); err == nil {
		t.Fatal("invalid signing key accepted")
	}
}
