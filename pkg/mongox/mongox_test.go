package mongox_test

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
)

func TestFilters(t *testing.T) {
	if f := mongox.AfterID(bson.D{}, ""); len(f) != 0 {
		t.Fatal("empty cursor must not filter")
	}
	if f := mongox.NotDeleted(mongox.AfterID(bson.D{}, "x")); len(f) != 2 || f[1].Key != "deleted_at" {
		t.Fatalf("filters: %v", f)
	}
}

func TestHelpers(t *testing.T) {
	client, db := mongotest.Start(t)
	ctx := context.Background()
	c := db.Collection("things")
	if err := mongox.Ping(client)(ctx); err != nil {
		t.Fatal(err)
	}
	if err := mongox.EnsureIndexes(ctx, c); err != nil {
		t.Fatal(err)
	}
	if err := mongox.EnsureIndexes(ctx, c, mongo.IndexModel{Keys: bson.D{{Key: "k", Value: 1}}, Options: options.Index().SetUnique(true)}); err != nil {
		t.Fatal(err)
	}
	err := mongox.WithTransaction(ctx, client, func(ctx context.Context) error {
		_, err := c.InsertOne(ctx, bson.D{{Key: "_id", Value: "a"}, {Key: "k", Value: 1}})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.InsertOne(ctx, bson.D{{Key: "_id", Value: "b"}, {Key: "k", Value: 1}})
	if !mongox.IsDuplicate(err) {
		t.Fatalf("expected duplicate, got %v", err)
	}
	rollback := errors.New("rollback")
	if err := mongox.WithTransaction(ctx, client, func(ctx context.Context) error {
		_, _ = c.InsertOne(ctx, bson.D{{Key: "_id", Value: "c"}, {Key: "k", Value: 3}})
		return rollback
	}); !errors.Is(err, rollback) {
		t.Fatalf("rollback: %v", err)
	}
	err = mongox.Primary(c).FindOne(ctx, bson.D{{Key: "_id", Value: "c"}}).Err()
	if !mongox.IsNotFound(err) {
		t.Fatalf("transaction not rolled back: %v", err)
	}
	if _, _, err := mongox.Connect(ctx, mongox.Config{URI: "mongodb://127.0.0.1:1/?serverSelectionTimeoutMS=200", Database: "x"}); err == nil {
		t.Fatal("unreachable mongo must fail")
	}
}
