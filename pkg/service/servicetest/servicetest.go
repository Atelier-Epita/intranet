// Package servicetest starts a whole service on MongoDB to test the wiring of its command.
package servicetest

import (
	"context"
	"encoding/base64"
	"maps"
	"net"
	"net/http"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

// timeout bounds the start and the stop of a service.
const timeout = 30 * time.Second

// Setenv configures a service on free ports and an empty database, without Kafka; it returns its settings.
func Setenv(t *testing.T, extra map[string]string) map[string]string {
	t.Helper()
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	signer, err := principal.NewSigner(key)
	if err != nil {
		t.Fatal(err)
	}
	env := map[string]string{
		"APP_ENV": "test", "HTTP_ADDR": freeAddr(t), "METRICS_ADDR": freeAddr(t), "KAFKA_BROKERS": "127.0.0.1:1",
		"PRINCIPAL_PUBLIC_KEY": signer.PublicKey(), "PRINCIPAL_SIGNING_KEY": key, "CRYPTO_KEK": key,
		"MONGO_URI": mongotest.URI(t), "MONGO_DATABASE": "test_" + ids.New(),
	}
	maps.Copy(env, extra)
	for k, v := range env {
		t.Setenv(k, v)
	}
	return env
}

func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	return l.Addr().String()
}

// Run starts a service, waits until it answers and every named job holds its lease, then stops it.
func Run(t *testing.T, run func(context.Context) error, jobs ...string) {
	t.Helper()
	env := Setenv(t, nil)
	client, db, err := mongox.Connect(t.Context(), mongox.Config{URI: env["MONGO_URI"], Database: env["MONGO_DATABASE"]})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Disconnect(context.Background()) }()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- run(ctx) }()

	ready := func() bool {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+env["HTTP_ADDR"]+"/healthz", nil)
		if err != nil {
			return false
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return false
		}
		_ = res.Body.Close()
		n, err := db.Collection("locks").CountDocuments(ctx, bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: append([]string{}, jobs...)}}}})
		return res.StatusCode == http.StatusOK && err == nil && int(n) == len(jobs)
	}
	deadline := time.After(timeout)
	for !ready() {
		select {
		case err := <-done:
			t.Fatalf("stopped early: %v", err)
		case <-deadline:
			t.Fatalf("not ready, or one of the jobs %v is not scheduled", jobs)
		case <-time.After(50 * time.Millisecond):
		}
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("stop: %v", err)
		}
	case <-time.After(timeout):
		t.Fatal("did not stop")
	}
}

// Rejects checks that a service refuses to start with each of the settings.
func Rejects(t *testing.T, run func(context.Context) error, settings map[string]map[string]string) {
	t.Helper()
	for name, extra := range settings {
		t.Run(name, func(t *testing.T) {
			Setenv(t, extra)
			ctx, cancel := context.WithTimeout(t.Context(), timeout)
			defer cancel()
			if err := run(ctx); err == nil || ctx.Err() != nil {
				t.Fatalf("started: %v", err)
			}
		})
	}
}
