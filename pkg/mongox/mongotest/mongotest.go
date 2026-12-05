// Package mongotest starts MongoDB for integration tests.
package mongotest

import (
	"context"
	"os"
	"sync"
	"testing"

	"github.com/moby/moby/api/types/container"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mongodb"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// TestImage is the MongoDB image used by integration tests.
const TestImage = "ghcr.io/hadkaz/psmdb-no-avx:8.0.38-16"

// openFiles is the file descriptor limit of the container: WiredTiger opens a file per collection
// and per index, and the databases of the tests of one binary pile up before they are reclaimed.
const openFiles = 65536

var (
	once   sync.Once
	uri    string
	uriErr error
)

// initiate makes the container a single-node replica set. The image ships no mongosh, so the
// testcontainers WithReplicaSet option cannot be used: it initiates through an exec of mongosh.
func initiate(ctx context.Context, c testcontainers.Container) error {
	ip, err := c.ContainerIP(ctx)
	if err != nil {
		return err
	}
	endpoint, err := c.PortEndpoint(ctx, "27017/tcp", "")
	if err != nil {
		return err
	}
	client, err := mongo.Connect(options.Client().ApplyURI("mongodb://" + endpoint + "/?directConnection=true"))
	if err != nil {
		return err
	}
	defer func() { _ = client.Disconnect(ctx) }()
	cfg := bson.D{{Key: "_id", Value: "rs0"}, {Key: "members", Value: bson.A{bson.D{{Key: "_id", Value: 0}, {Key: "host", Value: ip + ":27017"}}}}}
	return client.Database("admin").RunCommand(ctx, bson.D{{Key: "replSetInitiate", Value: cfg}}).Err()
}

// sharedURI starts one container per test binary (reaped by testcontainers when the binary exits).
func sharedURI(ctx context.Context) (string, error) {
	once.Do(func() {
		if uri = os.Getenv("MONGO_TEST_URI"); uri != "" {
			return
		}
		c, err := mongodb.Run(ctx, TestImage,
			testcontainers.WithCmdArgs("--replSet", "rs0", "--bind_ip_all"),
			testcontainers.WithHostConfigModifier(func(hc *container.HostConfig) {
				hc.Ulimits = []*container.Ulimit{{Name: "nofile", Soft: openFiles, Hard: openFiles}}
			}),
			testcontainers.WithAdditionalWaitStrategy(wait.ForLog("Transition to primary complete")),
			testcontainers.WithAdditionalLifecycleHooks(testcontainers.ContainerLifecycleHooks{
				PostStarts: []testcontainers.ContainerHook{initiate},
			}))
		if err != nil {
			uriErr = err
			return
		}
		if uri, uriErr = c.ConnectionString(ctx); uriErr == nil {
			uri += "?directConnection=true"
		}
	})
	return uri, uriErr
}

// URI returns the connection string of the shared test MongoDB, starting it if needed.
func URI(t testing.TB) string {
	t.Helper()
	u, err := sharedURI(context.Background())
	if err != nil {
		t.Fatalf("start mongo: %v", err)
	}
	return u
}

// Start starts a single-node replica set (or uses MONGO_TEST_URI) and
// returns a client and a fresh database. It skips the test in -short mode.
func Start(t testing.TB) (*mongo.Client, *mongo.Database) {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test")
	}
	ctx := context.Background()
	uri, err := sharedURI(ctx)
	if err != nil {
		t.Fatalf("start mongo: %v", err)
	}
	var client *mongo.Client
	var db *mongo.Database
	client, db, err = mongox.Connect(ctx, mongox.Config{URI: uri, Database: "test_" + ids.New()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = db.Drop(context.Background())
		_ = client.Disconnect(context.Background())
	})
	return client, db
}
