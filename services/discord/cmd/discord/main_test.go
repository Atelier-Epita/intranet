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

// TestRunUntilCancelled checks the wiring with the integration disabled, then enabled.
func TestRunUntilCancelled(t *testing.T) {
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	signer, err := principal.NewSigner(key)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range map[string]string{
		"APP_ENV": "test", "HTTP_ADDR": "127.0.0.1:0", "METRICS_ADDR": "127.0.0.1:0", "KAFKA_BROKERS": "127.0.0.1:1",
		"PRINCIPAL_PUBLIC_KEY": signer.PublicKey(), "PRINCIPAL_SIGNING_KEY": key,
		"MONGO_URI": mongotest.URI(t), "MONGO_DATABASE": "test_" + ids.New(),
		"EVENTS_URL": "http://127.0.0.1:1", "AUTHZ_URL": "http://127.0.0.1:1",
		"DISCORD_APPLICATION_ID": "42", "DISCORD_CLIENT_SECRET": "sec", "DISCORD_REDIRECT_URL": "http://127.0.0.1:1",
	} {
		t.Setenv(k, v)
	}
	discordURL, gatewayURL = "http://127.0.0.1:1", "ws://127.0.0.1:1" // never reach Discord
	for _, token := range []string{"", "bot-token"} {
		t.Setenv("DISCORD_BOT_TOKEN", token)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		err := run(ctx)
		cancel()
		if err != nil && !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal(err)
		}
	}
}
