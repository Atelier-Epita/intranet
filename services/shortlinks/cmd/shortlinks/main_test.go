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
	"github.com/Atelier-Epita/intranet/services/shortlinks/internal/config"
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
		Common: pkgconfig.Common{Service: "shortlinks", Env: pkgconfig.EnvTest, HTTPAddr: "127.0.0.1:0",
			MetricsAddr: "127.0.0.1:0", LogLevel: "error"},
		KafkaBrokers: []string{"127.0.0.1:1"}, PrincipalKey: signer.PublicKey(),
		MongoURI: mongotest.URI(t), MongoDatabase: "test_" + ids.New(),
		PublicWebURL: "http://localhost:3000", TTL: time.Hour, MinLength: 6,
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := serve(ctx, cfg, log); err != nil && !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
		t.Fatalf("serve: %v", err)
	}
	cfg.PrincipalKey = "%%%"
	if err := serve(context.Background(), cfg, log); err == nil {
		t.Fatal("invalid public key accepted")
	}
	cfg.PrincipalKey, cfg.MongoURI = signer.PublicKey(), "notamongouri"
	if err := serve(context.Background(), cfg, log); err == nil {
		t.Fatal("invalid mongo URI accepted")
	}
}
