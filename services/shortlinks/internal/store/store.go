// Package store holds the shortlinks MongoDB collection and its indexes.
package store

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// Service is the service name used in audit records.
const Service = "shortlinks"

// Store gives access to the shortlinks database.
type Store struct {
	*docstore.Store
	Links *mongo.Collection
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{Store: docstore.New(client, db, Service), Links: db.Collection("links")}
}

// EnsureIndexes creates the reuse lookup index and the TTL index that drops expired links.
func (s *Store) EnsureIndexes(ctx context.Context) error {
	return mongox.EnsureIndexes(ctx, s.Links,
		mongox.Index("path_hash"),
		mongo.IndexModel{Keys: bson.D{{Key: "expires_at", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0)},
	)
}
