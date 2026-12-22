package main

import (
	"context"
	"encoding/base64"
	"errors"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

// TestRunUntilCancelled checks the wiring: indexes, routes, consumer and jobs start together.
func TestRunUntilCancelled(t *testing.T) {
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	signer, err := principal.NewSigner(key)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range map[string]string{
		"APP_ENV": "test", "HTTP_ADDR": "127.0.0.1:0", "METRICS_ADDR": "127.0.0.1:0", "KAFKA_BROKERS": "127.0.0.1:1",
		"PRINCIPAL_PUBLIC_KEY": signer.PublicKey(), "PRINCIPAL_SIGNING_KEY": key, "CRYPTO_KEK": key,
		"MONGO_URI": mongotest.URI(t), "MONGO_DATABASE": "test_" + ids.New(),
		"AUTHZ_URL": "http://127.0.0.1:1", "MEMBERS_URL": "http://127.0.0.1:1", "SMTP_HOST": "127.0.0.1",
	} {
		t.Setenv(k, v)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := run(ctx); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}
