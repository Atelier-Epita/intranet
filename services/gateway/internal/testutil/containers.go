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
