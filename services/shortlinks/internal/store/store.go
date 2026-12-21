// Package store holds the shortlinks MongoDB collection, its indexes and the audited transaction helper.
package store

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
)

// Service is the service name used in audit records.
const Service = "shortlinks"

// Store gives access to the shortlinks database.
type Store struct {
	Client *mongo.Client
	DB     *mongo.Database
	Links  *mongo.Collection
	outbox *outbox.Outbox
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{Client: client, DB: db, Links: db.Collection("links"), outbox: outbox.New(db)}
}

// EnsureIndexes creates the reuse lookup index and the TTL index that drops expired links.
func (s *Store) EnsureIndexes(ctx context.Context) error {
	return mongox.EnsureIndexes(ctx, s.Links,
		mongo.IndexModel{Keys: bson.D{{Key: "path_hash", Value: 1}}},
		mongo.IndexModel{Keys: bson.D{{Key: "expires_at", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0)},
	)
}

// Tx runs fn in a transaction and enqueues the audit records it returns.
func (s *Store) Tx(ctx context.Context, fn func(ctx context.Context) ([]audit.Record, error)) error {
	return mongox.WithTransaction(ctx, s.Client, func(ctx context.Context) error {
		recs, err := fn(ctx)
		if err != nil {
			return err
		}
		msgs := make([]outbox.Message, 0, len(recs))
		for _, r := range recs {
			m, err := outbox.FromAudit(r)
			if err != nil {
				return err
			}
			msgs = append(msgs, m)
		}
		return s.outbox.Add(ctx, msgs...)
	})
}
