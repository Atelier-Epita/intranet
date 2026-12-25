package testutil

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"github.com/valkey-io/valkey-go"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/tlsx/tlstest"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/kv"
)

// ValkeyImage is the Valkey image used by integration tests.
const ValkeyImage = "valkey/valkey:9.1.2-alpine"

// RealValkey connects to VALKEY_TEST_ADDR or starts a Valkey container. It skips in -short mode.
func RealValkey(t testing.TB) *kv.Client {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test")
	}
	addr := os.Getenv("VALKEY_TEST_ADDR")
	if addr == "" {
		ctx := context.Background()
		c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
			ContainerRequest: testcontainers.ContainerRequest{
				Image: ValkeyImage, ExposedPorts: []string{"6379/tcp"},
				WaitingFor: wait.ForListeningPort("6379/tcp").WithStartupTimeout(time.Minute),
			},
			Started: true,
		})
		if err != nil {
			t.Fatalf("start valkey: %v", err)
		}
		t.Cleanup(func() { _ = c.Terminate(context.Background()) })
		host, _ := c.Host(ctx)
		port, err := c.MappedPort(ctx, "6379/tcp")
		if err != nil {
			t.Fatal(err)
		}
		addr = fmt.Sprintf("%s:%d", host, port.Num())
	}
	c, err := valkey.NewClient(kv.ClientOption(kv.Options{Addr: addr}))
	if err != nil {
		t.Fatalf("connect valkey: %v", err)
	}
	t.Cleanup(c.Close)
	return kv.New(c)
}

// SecureValkey starts a Valkey that only accepts TLS with a password, and returns its settings. It skips
// in -short mode.
func SecureValkey(t testing.TB) (addr, password string, tls config.TLS) {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test")
	}
	ctx := context.Background()
	password = "test-password"
	files := tlstest.Issue(t, "localhost", "127.0.0.1", dockerHost(t))
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image: ValkeyImage, ExposedPorts: []string{"6379/tcp"},
			Files: []testcontainers.ContainerFile{
				{HostFilePath: files.Cert, ContainerFilePath: "/tmp/cert.pem", FileMode: 0o644},
				{HostFilePath: files.Key, ContainerFilePath: "/tmp/key.pem", FileMode: 0o644},
			},
			Cmd: []string{"valkey-server", "--port", "0", "--tls-port", "6379", "--tls-cert-file", "/tmp/cert.pem",
				"--tls-key-file", "/tmp/key.pem", "--tls-auth-clients", "no", "--requirepass", password},
			WaitingFor: wait.ForListeningPort("6379/tcp").WithStartupTimeout(time.Minute),
		},
		Started: true,
	})
	if err != nil {
		t.Fatalf("start valkey: %v", err)
	}
	t.Cleanup(func() { _ = c.Terminate(context.Background()) })
	host, _ := c.Host(ctx)
	port, err := c.MappedPort(ctx, "6379/tcp")
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%s:%d", host, port.Num()), password, config.TLS{Enabled: true, CAFile: files.CA}
}

// dockerHost returns the address of the published ports: not localhost when the tests run in a container.
func dockerHost(t testing.TB) string {
	t.Helper()
	p, err := testcontainers.NewDockerProvider()
	if err != nil {
		t.Fatalf("docker: %v", err)
	}
	defer func() { _ = p.Close() }()
	host, err := p.DaemonHost(context.Background())
	if err != nil {
		t.Fatalf("docker host: %v", err)
	}
	return host
}
