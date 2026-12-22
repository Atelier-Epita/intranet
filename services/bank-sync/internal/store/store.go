// Package store holds the bank-sync MongoDB collections and indexes.
package store

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// Service is the service name used in events and audit records.
const Service = "bank-sync"

// Store gives access to the bank-sync database.
type Store struct {
	*docstore.Store
	Connections  *mongo.Collection
	Accounts     *mongo.Collection
	Transactions *mongo.Collection
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{
		Store:       docstore.New(client, db, Service),
		Connections: db.Collection("connections"), Accounts: db.Collection("accounts"),
		Transactions: db.Collection("transactions"),
	}
}

// EnsureIndexes creates every index (one per query path).
func (s *Store) EnsureIndexes(ctx context.Context) error {
	newestFirst := bson.D{{Key: "booking_date", Value: -1}, {Key: "_id", Value: -1}}
	by := func(key string) mongo.IndexModel {
		return mongo.IndexModel{Keys: append(bson.D{{Key: key, Value: 1}}, newestFirst...)}
	}
	return mongox.Indexes{
		s.Connections:  {mongox.Index("deleted_at", "site_id", "_id"), mongox.Index("status", "expires_at")},
		s.Accounts:     {mongox.Unique("connection_id", "ref"), mongox.Index("site_id", "_id")},
		s.Transactions: {mongox.Unique("account_id", "provider_id"), by("account_id"), by("site_id"), {Keys: newestFirst}},
	}.Ensure(ctx)
}
