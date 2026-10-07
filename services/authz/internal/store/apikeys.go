package store

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// KeyFilter narrows API key listings.
type KeyFilter struct {
	OwnerKind principal.OwnerKind
	OwnerID   string
	// Active excludes revoked keys.
	Active bool
}

func (f KeyFilter) bson() bson.D {
	d := bson.D{}
	if f.OwnerKind != "" {
		d = append(d, bson.E{Key: "owner_kind", Value: f.OwnerKind})
	}
	if f.OwnerID != "" {
		d = append(d, bson.E{Key: "owner_id", Value: f.OwnerID})
	}
	if f.Active {
		d = append(d, bson.E{Key: "revoked_at", Value: nil})
	}
	return d
}

// Key returns an API key by ID.
func (s *Store) Key(ctx context.Context, id string) (model.APIKey, bool, error) {
	return findOne[model.APIKey](ctx, s.Keys, bson.D{{Key: "_id", Value: id}})
}

// KeyByPrefix returns an API key by its public prefix.
func (s *Store) KeyByPrefix(ctx context.Context, prefix string) (model.APIKey, bool, error) {
	return findOne[model.APIKey](ctx, s.Keys, bson.D{{Key: "prefix", Value: prefix}})
}

// ListKeys returns a page of API keys.
func (s *Store) ListKeys(ctx context.Context, f KeyFilter, after string, limit int) ([]model.APIKey, error) {
	return page[model.APIKey](ctx, s.Keys, f.bson(), after, limit)
}

// FindKeys returns every API key matching f.
func (s *Store) FindKeys(ctx context.Context, f KeyFilter) ([]model.APIKey, error) {
	return findAll[model.APIKey](ctx, mongox.Primary(s.Keys), f.bson())
}

// TouchKey records a key use, at most once per minute.
func (s *Store) TouchKey(ctx context.Context, id string, now time.Time) error {
	_, err := s.Keys.UpdateOne(ctx, bson.D{{Key: "_id", Value: id}, {Key: "$or", Value: bson.A{
		bson.D{{Key: "last_used_at", Value: nil}},
		bson.D{{Key: "last_used_at", Value: bson.D{{Key: "$lt", Value: now.Add(-time.Minute)}}}},
	}}}, bson.D{{Key: "$set", Value: bson.D{{Key: "last_used_at", Value: now}}}})
	if err != nil {
		return fmt.Errorf("store: touch key: %w", err)
	}
	return nil
}
