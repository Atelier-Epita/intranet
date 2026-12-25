// Package store holds the files MongoDB collection and indexes.
package store

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// Service is the service name used in events and audit records.
const Service = "files"

// Store gives access to the files database.
type Store struct {
	*docstore.Store
	Files *mongo.Collection
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{Store: docstore.New(client, db, Service), Files: db.Collection("files")}
}

// EnsureIndexes creates one index per query path.
func (s *Store) EnsureIndexes(ctx context.Context) error {
	purge := mongox.Index("purge_at")
	purge.Options = options.Index().SetPartialFilterExpression(bson.D{{Key: "purge_at", Value: bson.D{{Key: "$type", Value: "date"}}}})
	return mongox.EnsureIndexes(ctx, s.Files, mongox.Index("owner", "deleted_at", "_id"),
		mongox.Index("uploaded_by", "deleted_at", "_id"), purge)
}
