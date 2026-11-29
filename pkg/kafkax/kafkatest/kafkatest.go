// Package kafkatest starts a single-node Kafka (KRaft) for integration tests.
package kafkatest

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// Image is the Kafka image used by integration tests.
const Image = "apache/kafka:4.3.1"

// Start returns broker addresses (or KAFKA_TEST_BROKERS). It skips in -short mode.
func Start(t testing.TB) []string {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test")
	}
	if b := os.Getenv("KAFKA_TEST_BROKERS"); b != "" {
		return strings.Split(b, ",")
	}
	ctx := context.Background()
	host, bind := brokerHost(ctx, t)
	port := freePort(t)
	addr := net.JoinHostPort(host, fmt.Sprint(port))
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        Image,
			ExposedPorts: []string{"9092/tcp"},
			Env: map[string]string{
				"KAFKA_NODE_ID":                                  "1",
				"KAFKA_PROCESS_ROLES":                            "broker,controller",
				"KAFKA_LISTENERS":                                "PLAINTEXT://:9092,CONTROLLER://:9093",
				"KAFKA_ADVERTISED_LISTENERS":                     "PLAINTEXT://" + addr,
				"KAFKA_CONTROLLER_LISTENER_NAMES":                "CONTROLLER",
				"KAFKA_LISTENER_SECURITY_PROTOCOL_MAP":           "CONTROLLER:PLAINTEXT,PLAINTEXT:PLAINTEXT",
				"KAFKA_CONTROLLER_QUORUM_VOTERS":                 "1@localhost:9093",
				"KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR":         "1",
				"KAFKA_GROUP_INITIAL_REBALANCE_DELAY_MS":         "0",
				"KAFKA_TRANSACTION_STATE_LOG_MIN_ISR":            "1",
				"KAFKA_TRANSACTION_STATE_LOG_REPLICATION_FACTOR": "1",
			},
			HostConfigModifier: func(hc *container.HostConfig) {
				hc.PortBindings = network.PortMap{network.MustParsePort("9092/tcp"): {
					{HostIP: bind, HostPort: fmt.Sprint(port)},
				}}
			},
			WaitingFor: wait.ForLog("Kafka Server started").WithStartupTimeout(2 * time.Minute),
		},
		Started: true,
	})
	if err != nil {
		t.Fatalf("start kafka: %v", err)
	}
	t.Cleanup(func() { _ = c.Terminate(context.Background()) })
	return []string{addr}
}

// brokerHost returns the address under which published container ports are reachable, resolved like
// testcontainers does for Container.Host: loopback on a dev machine, the Docker host gateway from
// inside a container. bind is the host IP to publish on (zero, meaning all interfaces, for a hostname).
func brokerHost(ctx context.Context, t testing.TB) (host string, bind netip.Addr) {
	t.Helper()
	p, err := testcontainers.NewDockerProvider()
	if err != nil {
		t.Fatalf("docker provider: %v", err)
	}
	defer func() { _ = p.Close() }()
	if host, err = p.DaemonHost(ctx); err != nil {
		t.Fatalf("docker host: %v", err)
	}
	if host == "localhost" {
		host = "127.0.0.1"
	}
	bind, _ = netip.ParseAddr(host)
	return host, bind
}

func freePort(t testing.TB) int {
	l, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	return l.Addr().(*net.TCPAddr).Port
}
