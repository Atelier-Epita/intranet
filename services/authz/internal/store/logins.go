package store

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// AddLogin stores a login attempt; duplicates (same event ID) are ignored.
func (s *Store) AddLogin(ctx context.Context, l model.Login) error {
	if _, err := s.Logins.InsertOne(ctx, l); err != nil && !mongox.IsDuplicate(err) {
		return err
	}
	return nil
}

// ListLogins returns a page of logins, newest first, optionally for one user.
// before is the ID of the last item of the previous page.
func (s *Store) ListLogins(ctx context.Context, userID, before string, limit int) ([]model.Login, error) {
	f := bson.D{}
	if userID != "" {
		f = bson.D{{Key: "user_id", Value: userID}}
	}
	return mongox.PageDesc[model.Login](ctx, s.Logins, f, before, limit)
}

// DeleteLogins removes the login history of a user.
func (s *Store) DeleteLogins(ctx context.Context, userID string) error {
	_, err := s.Logins.DeleteMany(ctx, bson.D{{Key: "user_id", Value: userID}})
	return err
}

// PurgeLogins removes the logins older than before, and returns their number.
func (s *Store) PurgeLogins(ctx context.Context, before time.Time) (int, error) {
	res, err := s.Logins.DeleteMany(ctx, bson.D{{Key: "time", Value: bson.D{{Key: "$lt", Value: before}}}})
	if err != nil {
		return 0, err
	}
	return int(res.DeletedCount), nil
}

// marker is a time kept in the settings under a prefixed name.
type marker struct {
	ID   string    `bson:"_id"`
	Time time.Time `bson:"time"`
}

func (s *Store) putMarker(ctx context.Context, m marker) error {
	_, err := s.Settings.ReplaceOne(ctx, mongox.ByID(m.ID), m, options.Replace().SetUpsert(true))
	return err
}

// Watermark returns the time stored under name (zero when unset).
func (s *Store) Watermark(ctx context.Context, name string) (time.Time, error) {
	m, _, err := mongox.Get[marker](ctx, s.Settings, mongox.ByID("watermark:"+name))
	return m.Time, err
}

// SetWatermark stores a time under name.
func (s *Store) SetWatermark(ctx context.Context, name string, t time.Time) error {
	return s.putMarker(ctx, marker{ID: "watermark:" + name, Time: t})
}
