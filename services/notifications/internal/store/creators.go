package store

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type creator struct {
	ID     string `bson:"_id"`
	UserID string `bson:"user_id"`
}

// SetCreator remembers the creator of a finance invoice (idempotent).
func (s *Store) SetCreator(ctx context.Context, invoiceID, userID string) error {
	_, err := s.Creators.UpdateOne(ctx, ByID(invoiceID), bson.D{{Key: "$setOnInsert", Value: creator{ID: invoiceID, UserID: userID}}},
		options.UpdateOne().SetUpsert(true))
	return err
}

// Creator returns the creator of a finance invoice, empty when unknown.
func (s *Store) Creator(ctx context.Context, invoiceID string) (string, error) {
	c, _, err := Get[creator](ctx, s.Creators, ByID(invoiceID))
	return c.UserID, err
}

// ForgetCreator removes a user from the invoice creators (erasure).
func (s *Store) ForgetCreator(ctx context.Context, userID string) error {
	_, err := s.Creators.DeleteMany(ctx, bson.D{{Key: "user_id", Value: userID}})
	return err
}
