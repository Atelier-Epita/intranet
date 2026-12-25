// Package store holds the devices MongoDB collections and indexes.
package store

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// Service is the service name used in events, audit records and the service principal.
const Service = "devices"

// Store gives access to the devices database.
type Store struct {
	*docstore.Store
	Devices  *mongo.Collection
	Jobs     *mongo.Collection
	Prints   *mongo.Collection
	Counters *mongo.Collection
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{
		Store: docstore.New(client, db, Service), Devices: db.Collection("devices"), Jobs: db.Collection("jobs"),
		Prints: db.Collection("prints"), Counters: db.Collection("counters"),
	}
}

// newest is an index on keys for lists sorted by descending _id.
func newest(keys ...string) mongo.IndexModel {
	m := mongox.Index(keys...)
	m.Keys = append(m.Keys.(bson.D), bson.E{Key: "_id", Value: -1})
	return m
}

// EnsureIndexes creates every index (one per query path).
func (s *Store) EnsureIndexes(ctx context.Context) error {
	source := mongox.Index("source_id")
	source.Options = options.Index().SetUnique(true).SetSparse(true)
	idx := mongox.Index
	return mongox.Indexes{
		s.Devices: {
			idx("deleted_at", "site_id", "_id"), idx("deleted_at", "kind", "_id"), idx("deleted_at", "status", "_id"),
			idx("kind", "moonraker.enabled"), idx("status", "last_seen_at"),
		},
		s.Jobs: {
			source, idx("device_id", "status", "_id"), idx("site_id", "type", "status", "device_id", "_id"),
			idx("status", "delivered_at"), idx("status", "started_at"), idx("consumables.status"),
			newest("site_id"), newest("device_id"), newest("type"),
		},
		s.Prints: {mongox.Unique("device_id", "moonraker_job_id"), newest("device_id"), newest("user_id"), idx("stock.status")},
	}.Ensure(ctx)
}

// Next increments and returns the named counter (round robin).
func (s *Store) Next(ctx context.Context, name string) (int64, error) {
	var out struct {
		N int64 `bson:"n"`
	}
	err := s.Counters.FindOneAndUpdate(ctx, mongox.ByID(name), bson.D{{Key: "$inc", Value: bson.D{{Key: "n", Value: 1}}}},
		options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)).Decode(&out)
	if err != nil {
		return 0, fmt.Errorf("store: counter %s: %w", name, err)
	}
	return out.N, nil
}
