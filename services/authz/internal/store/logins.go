package store

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// AddLogin stores a login attempt; duplicates (same event ID) are ignored.
func (s *Store) AddLogin(ctx context.Context, l model.Login) error {
	if _, err := s.Logins.InsertOne(ctx, l); err != nil && !mongox.IsDuplicate(err) {
		return fmt.Errorf("store: add login: %w", err)
	}
	return nil
}

// ListLogins returns a page of logins, newest first, optionally for one user.
// before is the ID of the last item of the previous page.
func (s *Store) ListLogins(ctx context.Context, userID, before string, limit int) ([]model.Login, error) {
	f := bson.D{}
	if userID != "" {
		f = append(f, bson.E{Key: "user_id", Value: userID})
	}
	if before != "" {
		f = append(f, bson.E{Key: "_id", Value: bson.D{{Key: "$lt", Value: before}}})
	}
	return findAll[model.Login](ctx, s.Logins, f,
		options.Find().SetSort(bson.D{{Key: "_id", Value: -1}}).SetLimit(int64(limit)))
}

// DeleteLogins removes the login history of a user.
func (s *Store) DeleteLogins(ctx context.Context, userID string) error {
	if _, err := s.Logins.DeleteMany(ctx, bson.D{{Key: "user_id", Value: userID}}); err != nil {
		return fmt.Errorf("store: delete logins: %w", err)
	}
	return nil
}

type marker struct {
	ID   string    `bson:"_id"`
	Time time.Time `bson:"time"`
}

// Watermark returns the time stored under name (zero when unset).
func (s *Store) Watermark(ctx context.Context, name string) (time.Time, error) {
	m, _, err := findOne[marker](ctx, s.Settings, bson.D{{Key: "_id", Value: "watermark:" + name}})
	return m.Time, err
}

// SetWatermark stores a time under name.
func (s *Store) SetWatermark(ctx context.Context, name string, t time.Time) error {
	_, err := s.Settings.ReplaceOne(ctx, bson.D{{Key: "_id", Value: "watermark:" + name}},
		marker{ID: "watermark:" + name, Time: t}, options.Replace().SetUpsert(true))
	if err != nil {
		return fmt.Errorf("store: watermark: %w", err)
	}
	return nil
}
