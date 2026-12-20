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
	"github.com/Atelier-Epita/intranet/services/discord/internal/config"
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
		Common: pkgconfig.Common{Service: "discord", Env: pkgconfig.EnvTest, HTTPAddr: "127.0.0.1:0",
			MetricsAddr: "127.0.0.1:0", LogLevel: "error"},
		KafkaBrokers: []string{"127.0.0.1:1"}, PrincipalKey: signer.PublicKey(),
		SigningKey: base64.StdEncoding.EncodeToString(priv),
		MongoURI:   mongotest.URI(t), MongoDatabase: "test_" + ids.New(),
		EventsURL: "http://127.0.0.1:1", AuthzURL: "http://127.0.0.1:1", PublicWebURL: "http://127.0.0.1:1",
		SyncWindow: time.Hour, ReconcileInterval: time.Hour,
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	discordURL, gatewayURL = "http://127.0.0.1:1", "ws://127.0.0.1:1" // never reach Discord
	for _, token := range []string{"", "bot-token"} {
		cfg.BotToken, cfg.ApplicationID, cfg.ClientSecret = token, "42", "sec"
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		err = serve(ctx, cfg, log)
		cancel()
		if err != nil && !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
			t.Fatalf("serve: %v", err)
		}
	}
	cfg.PrincipalKey = "%%%"
	if err := serve(context.Background(), cfg, log); err == nil {
		t.Fatal("invalid public key accepted")
	}
	cfg.PrincipalKey, cfg.SigningKey = signer.PublicKey(), "%%%"
	if err := serve(context.Background(), cfg, log); err == nil {
		t.Fatal("invalid signing key accepted")
	}
}

func TestRunStopsOnInvalidKey(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "%%%")
	t.Setenv("PRINCIPAL_SIGNING_KEY", "%%%")
	t.Setenv("MONGO_URI", mongotest.URI(t))
	t.Setenv("MONGO_DATABASE", "test_"+ids.New())
	t.Setenv("DISCORD_BOT_TOKEN", "")
	t.Setenv("LOG_LEVEL", "error")
	if err := run(); err == nil {
		t.Fatal("run() with an invalid public key succeeded")
	}
}
