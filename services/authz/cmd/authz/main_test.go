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

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/permify/permifytest"
	"github.com/Atelier-Epita/intranet/services/authz/internal/seed"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
)

// freeAddr returns a loopback address with a currently free port.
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
	if err := run(context.Background()); err == nil {
		t.Fatal("missing configuration must fail")
	}
}

func TestRun(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}
	uri, permifyAddr, dbName := mongotest.URI(t), permifytest.Addr(t), "cmd_"+ids.New()
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	addr := freeAddr(t)
	for k, v := range map[string]string{
		"APP_ENV": "development", "HTTP_ADDR": addr, "METRICS_ADDR": freeAddr(t), "KAFKA_BROKERS": "127.0.0.1:1",
		"PRINCIPAL_PUBLIC_KEY": base64.StdEncoding.EncodeToString(pub), "MONGO_URI": uri, "MONGO_DATABASE": dbName,
		"PERMIFY_ADDR": permifyAddr, "PERMIFY_TENANT": "cmd-" + ids.New(), "KEYCLOAK_URL": "",
		"CRYPTO_KEK": base64.StdEncoding.EncodeToString(make([]byte, 32)),
	} {
		t.Setenv(k, v)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- run(ctx) }()

	if code := waitListening(t, done, "http://"+addr+"/healthz"); code != http.StatusOK {
		t.Fatalf("healthz: %d", code)
	}
	client, db, err := mongox.Connect(ctx, mongox.Config{URI: uri, Database: dbName})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = db.Drop(context.Background())
		_ = client.Disconnect(context.Background())
	})
	st := store.New(client, db)
	admin, found, err := st.RoleByName(ctx, seed.AdminRole, "")
	if err != nil || !found {
		t.Fatalf("seeded admin role: %v %v", found, err)
	}
	if _, found, _ := st.ActiveAssignment(ctx, admin.ID, model.SubjectUser, seed.DevAdminID); !found {
		t.Fatal("development admin not assigned")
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

// waitListening polls url until the server answers, failing if run returns first or a minute passes.
func waitListening(t *testing.T, done <-chan error, url string) int {
	t.Helper()
	deadline := time.After(time.Minute)
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case err := <-done:
			t.Fatalf("run returned early: %v", err)
		case <-deadline:
			t.Fatal("server not listening")
		case <-tick.C:
			req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
			if resp, err := http.DefaultClient.Do(req); err == nil {
				_ = resp.Body.Close()
				return resp.StatusCode
			}
		}
	}
}
