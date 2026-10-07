// Package permifytest starts Permify for integration tests.
package permifytest

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/authz/internal/permify"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
)

// Image is the Permify image used by integration tests.
const Image = "ghcr.io/permify/permify:v1.7.4"

// Addr returns a Permify gRPC address (PERMIFY_TEST_ADDR or a container). It skips in -short mode.
func Addr(t testing.TB) string {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test")
	}
	if a := os.Getenv("PERMIFY_TEST_ADDR"); a != "" {
		return a
	}
	ctx := context.Background()
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image: Image, Cmd: []string{"serve", "--database-engine=memory"},
			ExposedPorts: []string{"3478/tcp"},
			WaitingFor:   wait.ForListeningPort("3478/tcp").WithStartupTimeout(time.Minute),
		},
		Started: true,
	})
	if err != nil {
		t.Fatalf("start permify: %v", err)
	}
	t.Cleanup(func() { _ = c.Terminate(context.Background()) })
	ep, err := c.PortEndpoint(ctx, "3478/tcp", "")
	if err != nil {
		t.Fatal(err)
	}
	return ep
}

// Start returns a client on a fresh tenant with the generated schema written.
func Start(t testing.TB) *permify.Client {
	t.Helper()
	c, err := permify.Dial(permify.Config{Endpoint: Addr(t), Tenant: "test-" + ids.New()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	ctx := context.Background()
	var lastErr error
	for range 30 { // the gRPC port opens before the server is ready
		if lastErr = c.EnsureTenant(ctx); lastErr == nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if lastErr != nil {
		t.Fatal(lastErr)
	}
	if err := c.WriteSchema(ctx, schema.Generate()); err != nil {
		t.Fatal(err)
	}
	return c
}
