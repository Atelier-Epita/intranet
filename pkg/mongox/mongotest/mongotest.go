// Package mongotest starts MongoDB for integration tests.
package mongotest

import (
	"context"
	"os"
	"testing"

	"github.com/testcontainers/testcontainers-go/modules/mongodb"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// TestImage is the MongoDB image used by integration tests.
const TestImage = "mongo:9.0.2"

// Start starts a single-node replica set (or uses MONGO_TEST_URI) and
// returns a client and a fresh database. It skips the test in -short mode.
func Start(t testing.TB) (*mongo.Client, *mongo.Database) {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test")
	}
	ctx := context.Background()
	uri := os.Getenv("MONGO_TEST_URI")
	if uri == "" {
		c, err := mongodb.Run(ctx, TestImage, mongodb.WithReplicaSet("rs0"))
		if err != nil {
			t.Fatalf("start mongo: %v", err)
		}
		t.Cleanup(func() { _ = c.Terminate(context.Background()) })
		if uri, err = c.ConnectionString(ctx); err != nil {
			t.Fatal(err)
		}
		uri += "&directConnection=true"
	}
	client, db, err := mongox.Connect(ctx, mongox.Config{URI: uri, Database: "test_" + ids.New()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = db.Drop(context.Background())
		_ = client.Disconnect(context.Background())
	})
	return client, db
}
