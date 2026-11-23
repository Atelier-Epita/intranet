package mongotest

import (
	"context"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestStart(t *testing.T) {
	ctx := context.Background()
	client, db := Start(t)
	if err := client.Ping(ctx, nil); err != nil {
		t.Fatalf("ping: %v", err)
	}
	if !strings.HasPrefix(db.Name(), "test_") {
		t.Errorf("database name = %q, want test_ prefix", db.Name())
	}
	if _, err := db.Collection("c").InsertOne(ctx, bson.D{{Key: "k", Value: 1}}); err != nil {
		t.Fatalf("insert: %v", err)
	}
	if _, other := Start(t); other.Name() == db.Name() {
		t.Error("Start reused a database")
	}
	if URI(t) == "" {
		t.Error("URI is empty")
	}
}
