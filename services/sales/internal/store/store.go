// Package store holds the sales MongoDB collections, indexes, transactions and helpers.
//
// Catalogue documents are plain versioned documents: every write runs in a MongoDB transaction
// that also enqueues the domain events and audit records in the outbox.
package store

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
)

// Service is the service name used in events and audit records.
const Service = "sales"

// Store gives access to the sales database.
type Store struct {
	Client *mongo.Client
	DB     *mongo.Database
	outbox *outbox.Outbox

	Categories *mongo.Collection
	Products   *mongo.Collection
	Assets     *mongo.Collection
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{
		Client: client, DB: db, outbox: outbox.New(db),
		Categories: db.Collection("categories"), Products: db.Collection("products"), Assets: db.Collection("assets"),
	}
}

func idx(keys ...string) mongo.IndexModel {
	d := bson.D{}
	for _, k := range keys {
		d = append(d, bson.E{Key: k, Value: 1})
	}
	return mongo.IndexModel{Keys: d}
}

// uniqueWhenSet is a unique index on key applied to the documents holding it.
func uniqueWhenSet(key string) mongo.IndexModel {
	return mongo.IndexModel{Keys: bson.D{{Key: key, Value: 1}}, Options: options.Index().SetUnique(true).
		SetPartialFilterExpression(bson.D{{Key: key, Value: bson.D{{Key: "$exists", Value: true}}}})}
}

func partial(key string) mongo.IndexModel {
	return mongo.IndexModel{Keys: bson.D{{Key: key, Value: 1}}, Options: options.Index().
		SetPartialFilterExpression(bson.D{{Key: key, Value: bson.D{{Key: "$exists", Value: true}}}})}
}

// EnsureIndexes creates every index (one per query path).
func (s *Store) EnsureIndexes(ctx context.Context) error {
	sets := []struct {
		c *mongo.Collection
		m []mongo.IndexModel
	}{
		{s.Categories, []mongo.IndexModel{uniqueWhenSet("name_key"), idx("deleted_at", "_id"), partial("purge_at")}},
		{s.Products, []mongo.IndexModel{
			uniqueWhenSet("sku_keys"), idx("deleted_at", "_id"), idx("deleted_at", "category_id", "_id"),
			idx("deleted_at", "kind", "_id"), idx("deleted_at", "active", "_id"), idx("search_terms", "_id"),
			idx("components.product_id"), partial("purge_at"),
		}},
		{s.Assets, []mongo.IndexModel{idx("owner_type", "owner_id", "deleted_at", "_id"), idx("file_id")}},
	}
	for _, set := range sets {
		if err := mongox.EnsureIndexes(ctx, set.c, set.m...); err != nil {
			return err
		}
	}
	return nil
}
