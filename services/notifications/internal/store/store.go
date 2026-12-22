// Package store holds the notifications MongoDB collections and indexes.
package store

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
)

// Store gives access to the notifications database.
type Store struct {
	*docstore.Store

	Notifications *mongo.Collection
	Deliveries    *mongo.Collection
	Webhooks      *mongo.Collection
	Preferences   *mongo.Collection
	Broadcasts    *mongo.Collection
	// Creators maps finance invoices to their creator (for "invoice paid").
	Creators *mongo.Collection
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{
		Store:         docstore.New(client, db, model.Service),
		Notifications: db.Collection("notifications"), Deliveries: db.Collection("deliveries"),
		Webhooks: db.Collection("webhooks"), Preferences: db.Collection("preferences"),
		Broadcasts: db.Collection("broadcasts"), Creators: db.Collection("invoice_creators"),
	}
}

// EnsureIndexes creates every index (one per query path).
func (s *Store) EnsureIndexes(ctx context.Context) error {
	idx, unique := mongox.Index, mongox.Unique
	return mongox.Indexes{
		s.Notifications: {unique("event_id", "user_id"), idx("user_id", "_id"), idx("user_id", "read_at", "_id")},
		s.Deliveries:    {unique("key"), idx("status", "next_attempt_at"), idx("user_id", "_id"), idx("webhook_id", "_id")},
		s.Webhooks:      {idx("scope", "owner_id", "_id"), idx("owner_id", "kind", "active")},
		s.Preferences:   {idx("user_id"), idx("type", "channels")},
	}.Ensure(ctx)
}

// InsertIgnoringDuplicates inserts docs unordered and ignores duplicate key errors (idempotent
// writes); it returns the number of inserted documents.
func InsertIgnoringDuplicates(ctx context.Context, c *mongo.Collection, docs []any) (int, error) {
	if len(docs) == 0 {
		return 0, nil
	}
	_, err := c.InsertMany(ctx, docs, options.InsertMany().SetOrdered(false))
	if err == nil {
		return len(docs), nil
	}
	bwe, ok := errors.AsType[mongo.BulkWriteException](err)
	if !ok || bwe.WriteConcernError != nil {
		return 0, fmt.Errorf("store: insert %s: %w", c.Name(), err)
	}
	for _, we := range bwe.WriteErrors {
		if !we.HasErrorCode(11000) {
			return 0, fmt.Errorf("store: insert %s: %w", c.Name(), err)
		}
	}
	return len(docs) - len(bwe.WriteErrors), nil
}

type creator struct {
	ID     string `bson:"_id"`
	UserID string `bson:"user_id"`
}

// SetCreator remembers the creator of a finance invoice (idempotent).
func (s *Store) SetCreator(ctx context.Context, invoiceID, userID string) error {
	_, err := s.Creators.UpdateOne(ctx, mongox.ByID(invoiceID), bson.D{{Key: "$setOnInsert", Value: creator{ID: invoiceID, UserID: userID}}},
		options.UpdateOne().SetUpsert(true))
	return err
}

// Creator returns the creator of a finance invoice, empty when unknown.
func (s *Store) Creator(ctx context.Context, invoiceID string) (string, error) {
	c, _, err := mongox.Get[creator](ctx, s.Creators, mongox.ByID(invoiceID))
	return c.UserID, err
}
