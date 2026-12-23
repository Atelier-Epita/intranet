package store

import (
	"context"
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
	return s.key(ctx, mongox.ByID(id))
}

// KeyByPrefix returns an API key by its public prefix.
func (s *Store) KeyByPrefix(ctx context.Context, prefix string) (model.APIKey, bool, error) {
	return s.key(ctx, bson.D{{Key: "prefix", Value: prefix}})
}

// key loads an API key and whether its owner is suspended.
func (s *Store) key(ctx context.Context, filter bson.D) (model.APIKey, bool, error) {
	k, found, err := mongox.Get[model.APIKey](ctx, s.Keys, filter)
	if err == nil && found && k.OwnerKind == principal.OwnerUser {
		_, k.Suspended, err = mongox.Get[marker](ctx, s.Settings, mongox.ByID(suspendedID(k.OwnerID)))
	}
	return k, found, err
}

func suspendedID(userID string) string { return "suspended:" + userID }

// SuspendUser disables the API keys of a user, present and future, until ResumeUser.
func (s *Store) SuspendUser(ctx context.Context, userID string, at time.Time) error {
	return s.putMarker(ctx, marker{ID: suspendedID(userID), Time: at})
}

// ResumeUser reverts SuspendUser.
func (s *Store) ResumeUser(ctx context.Context, userID string) error {
	_, err := s.Settings.DeleteOne(ctx, mongox.ByID(suspendedID(userID)))
	return err
}

// ListKeys returns a page of API keys.
func (s *Store) ListKeys(ctx context.Context, f KeyFilter, after string, limit int) ([]model.APIKey, error) {
	return mongox.Page[model.APIKey](ctx, s.Keys, f.bson(), after, limit)
}

// FindKeys returns every API key matching f.
func (s *Store) FindKeys(ctx context.Context, f KeyFilter) ([]model.APIKey, error) {
	return mongox.Find[model.APIKey](ctx, mongox.Primary(s.Keys), f.bson())
}

// KeysGrantingAny returns every active API key with a grant of one of the permissions, even one that left
// the catalogue.
func (s *Store) KeysGrantingAny(ctx context.Context, permissions []string) ([]model.APIKey, error) {
	return mongox.Find[model.APIKey](ctx, mongox.Primary(s.Keys), append(KeyFilter{Active: true}.bson(), grantingAny(permissions)...))
}

// TouchKey records a key use, at most once per minute.
func (s *Store) TouchKey(ctx context.Context, id string, now time.Time) error {
	_, err := s.Keys.UpdateOne(ctx, bson.D{{Key: "_id", Value: id}, {Key: "$or", Value: bson.A{
		bson.D{{Key: "last_used_at", Value: nil}},
		bson.D{{Key: "last_used_at", Value: bson.D{{Key: "$lt", Value: now.Add(-time.Minute)}}}},
	}}}, bson.D{{Key: "$set", Value: bson.D{{Key: "last_used_at", Value: now}}}})
	return err
}
