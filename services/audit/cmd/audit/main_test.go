package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"net"
	"net/http"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/services/audit/internal/store"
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

// startImmudb returns immudb connection options (IMMUDB_TEST_ADDRESS or a container) once it accepts sessions.
func startImmudb(t *testing.T) store.Options {
	t.Helper()
	ctx := context.Background()
	o := store.Options{User: "immudb", Password: "immudb", Database: "defaultdb", IPRetention: time.Hour}
	_, o.DB = mongotest.Start(t)
	if addr := os.Getenv("IMMUDB_TEST_ADDRESS"); addr != "" {
		o.Address, o.Password = addr, os.Getenv("IMMUDB_TEST_PASSWORD")
		o.Port, _ = strconv.Atoi(os.Getenv("IMMUDB_TEST_PORT"))
	} else {
		c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
			ContainerRequest: testcontainers.ContainerRequest{
				Image: "codenotary/immudb:1.11.2", ExposedPorts: []string{"3322/tcp"},
				WaitingFor: wait.ForListeningPort("3322/tcp").WithStartupTimeout(time.Minute),
			},
			Started: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Terminate(context.Background()) })
		host, _ := c.Host(ctx)
		port, _ := c.MappedPort(ctx, "3322/tcp")
		o.Address, o.Port = host, int(port.Num())
	}
	var err error
	for range 20 { // immudb accepts connections slightly before sessions
		var s *store.Store
		if s, err = store.Open(ctx, o); err == nil {
			_ = s.Close(ctx)
			return o
		}
		time.Sleep(500 * time.Millisecond)
	}
	t.Fatal(err)
	return o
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
	o := startImmudb(t)
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	addr := freeAddr(t)
	for k, v := range map[string]string{
		"APP_ENV": "test", "HTTP_ADDR": addr, "METRICS_ADDR": freeAddr(t), "KAFKA_BROKERS": "127.0.0.1:1",
		"PRINCIPAL_PUBLIC_KEY": base64.StdEncoding.EncodeToString(pub), "IMMUDB_ADDRESS": o.Address,
		"IMMUDB_PORT": strconv.Itoa(o.Port), "IMMUDB_USER": o.User, "IMMUDB_PASSWORD": o.Password,
		"IMMUDB_DATABASE": o.Database, "MONGO_URI": mongotest.URI(t), "MONGO_DATABASE": o.DB.Name(),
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

// waitReady polls url until the server answers, failing if run returns first or a minute passes.
func waitReady(t *testing.T, done <-chan error, url string) int {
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
			resp, err := http.DefaultClient.Do(req)
			if err == nil {
				_ = resp.Body.Close()
				return resp.StatusCode
			}
		}
	}
}
