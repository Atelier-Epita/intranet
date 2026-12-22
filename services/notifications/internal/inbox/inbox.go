// Package inbox serves the in-app notification centre of a user and erases member data.
package inbox

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/store"
)

// Service reads and updates in-app notifications.
type Service struct {
	Store *store.Store
	Clock clock.Func
}

// View is a notification rendered in a locale.
type View struct {
	model.Notification
	Title string `json:"title"`
	Body  string `json:"body"`
}

// Render returns the view of n in locale.
func Render(n model.Notification, locale string) View {
	title, body := catalog.Render(n.Type, locale, n.Params)
	return View{Notification: n, Title: title, Body: body}
}

func mine(userID string) bson.D { return bson.D{{Key: "user_id", Value: userID}} }

func unread(userID string) bson.D { return append(mine(userID), bson.E{Key: "read_at", Value: nil}) }

// List returns a page of the notifications of a user, newest first.
func (s *Service) List(ctx context.Context, userID string, unreadOnly bool, before string, limit int) ([]model.Notification, error) {
	f := mine(userID)
	if unreadOnly {
		f = unread(userID)
	}
	return mongox.PageDesc[model.Notification](ctx, s.Store.Notifications, f, before, limit)
}

// UnreadCount counts the unread notifications of a user.
func (s *Service) UnreadCount(ctx context.Context, userID string) (int64, error) {
	return s.Store.Notifications.CountDocuments(ctx, unread(userID))
}

// MarkRead marks one notification of a user as read (idempotent).
func (s *Service) MarkRead(ctx context.Context, userID, id string) error {
	n, found, err := mongox.Get[model.Notification](ctx, s.Store.Notifications, append(mine(userID), bson.E{Key: "_id", Value: id}))
	switch {
	case err != nil:
		return err
	case !found:
		return problem.NotFound("notification_not_found", "notification not found")
	case n.ReadAt != nil:
		return nil
	}
	rec := s.Store.Record(ctx, "notifications.notification.read", n.ARN().String())
	return s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		_, err := s.Store.Notifications.UpdateOne(ctx, mongox.ByID(id), bson.D{{Key: "$set", Value: bson.D{{Key: "read_at", Value: s.Clock.Now()}}}})
		return err
	})
}

// MarkAllRead marks every unread notification of a user as read and returns how many changed.
func (s *Service) MarkAllRead(ctx context.Context, userID string) (int64, error) {
	var n int64
	rec := s.Store.Record(ctx, "notifications.notification.read_all", model.Notification{ID: "*"}.ARN().String())
	err := s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		res, err := s.Store.Notifications.UpdateMany(ctx, unread(userID), bson.D{{Key: "$set", Value: bson.D{{Key: "read_at", Value: s.Clock.Now()}}}})
		if err == nil {
			n = res.ModifiedCount
		}
		return err
	})
	return n, err
}
