// Package store holds the signatures MongoDB collection and indexes.
package store

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// Service is the service name used as principal and in events and audit records.
const Service = "signatures"

// Store gives access to the signatures database.
type Store struct {
	*docstore.Store
	Envelopes *mongo.Collection
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{Store: docstore.New(client, db, Service), Envelopes: db.Collection("envelopes")}
}

// EnsureIndexes creates one index per query path.
func (s *Store) EnsureIndexes(ctx context.Context) error {
	return mongox.EnsureIndexes(ctx, s.Envelopes,
		mongox.Index("provider_id"), mongox.Index("owner", "_id"), mongox.Index("status", "updated_at"))
}
