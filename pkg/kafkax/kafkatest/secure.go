package kafkatest

import (
	"context"
	"fmt"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/tlsx/tlstest"
)

const jaas = "org.apache.kafka.common.security.scram.ScramLoginModule required;"

// StartSecure starts a broker whose only client listener is TLS with SCRAM-SHA-512, and returns the
// settings to reach it. It skips in -short mode.
func StartSecure(t testing.TB) config.Kafka {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test")
	}
	ctx := context.Background()
	host, bind := brokerHost(ctx, t)
	port := freePort(t)
	addr := net.JoinHostPort(host, fmt.Sprint(port))
	files := tlstest.Issue(t, host)
	k := config.Kafka{Brokers: []string{addr}, TLS: config.TLS{Enabled: true, CAFile: files.CA},
		Username: "intranet", Password: "test-password"}

	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image: Image, ExposedPorts: []string{"9092/tcp"},
			Files: []testcontainers.ContainerFile{
				{Reader: strings.NewReader(readAll(t, files.Key) + readAll(t, files.Cert)), ContainerFilePath: "/tmp/server.pem", FileMode: 0o644},
				{Reader: strings.NewReader(readAll(t, files.CA)), ContainerFilePath: "/tmp/ca.pem", FileMode: 0o644},
				{Reader: strings.NewReader(secureProperties(addr)), ContainerFilePath: "/tmp/server.properties", FileMode: 0o644},
			},
			Entrypoint: []string{"bash", "-c"},
			Cmd: []string{"/opt/kafka/bin/kafka-storage.sh format --standalone -t MkU3OEVBNTcwNTJENDM2Qk -c /tmp/server.properties " +
				"--add-scram 'SCRAM-SHA-512=[name=" + k.Username + ",password=" + k.Password + "]' && " +
				"exec /opt/kafka/bin/kafka-server-start.sh /tmp/server.properties"},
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
	return k
}

func secureProperties(addr string) string {
	return strings.Join([]string{
		"node.id=1", "process.roles=broker,controller", "log.dirs=/tmp/kafka-logs",
		"listeners=SASL_SSL://:9092,CONTROLLER://localhost:9093", "advertised.listeners=SASL_SSL://" + addr,
		"controller.listener.names=CONTROLLER", "controller.quorum.bootstrap.servers=localhost:9093",
		"listener.security.protocol.map=CONTROLLER:PLAINTEXT,SASL_SSL:SASL_SSL",
		"inter.broker.listener.name=SASL_SSL", "sasl.mechanism.inter.broker.protocol=SCRAM-SHA-512",
		"sasl.enabled.mechanisms=SCRAM-SHA-512",
		`listener.name.sasl_ssl.scram-sha-512.sasl.jaas.config=` + jaas[:len(jaas)-1] + ` username="intranet" password="test-password";`,
		"ssl.keystore.type=PEM", "ssl.keystore.location=/tmp/server.pem",
		"ssl.truststore.type=PEM", "ssl.truststore.location=/tmp/ca.pem",
		"offsets.topic.replication.factor=1", "auto.create.topics.enable=true",
	}, "\n") + "\n"
}

func readAll(t testing.TB, path string) string {
	b, err := os.ReadFile(path) //nolint:gosec // file of the test
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
