package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	pkgconfig "github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/signatures/internal/config"
)

func TestRunFailsWithoutRequiredConfiguration(t *testing.T) {
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "")
	if err := run(); err == nil {
		t.Fatal("run() without PRINCIPAL_PUBLIC_KEY succeeded")
	}
}

func TestServeUntilCancelled(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := principal.NewSigner(base64.StdEncoding.EncodeToString(priv))
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		Common: pkgconfig.Common{Service: "signatures", Env: pkgconfig.EnvTest, HTTPAddr: "127.0.0.1:0",
			MetricsAddr: "127.0.0.1:0", LogLevel: "error"},
		KafkaBrokers: []string{"127.0.0.1:1"}, PrincipalKey: signer.PublicKey(),
		SigningKey: base64.StdEncoding.EncodeToString(priv),
		MongoURI:   mongotest.URI(t), MongoDatabase: "test_" + ids.New(),
		DocumensoURL: "http://127.0.0.1:1", DocumensoToken: "api_x", WebhookSecret: "0123456789abcdef01234567",
		MaxDocumentBytes: 1 << 20, SyncInterval: time.Hour, SyncAfter: time.Minute,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	err = serve(ctx, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil && !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
		t.Fatalf("serve: %v", err)
	}
	cfg.PrincipalKey = "%%%"
	if err := serve(context.Background(), cfg, slog.New(slog.NewTextHandler(io.Discard, nil))); err == nil {
		t.Fatal("invalid public key accepted")
	}
}
