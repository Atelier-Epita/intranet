package inbox

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/store"
)

// WebhookEraser deletes the webhooks of a user.
type WebhookEraser interface {
	EraseOwner(ctx context.Context, userID string) (int, error)
}

// Forgetter drops cached member data.
type Forgetter interface {
	Forget(id string)
}

// Eraser removes the notifications, preferences, deliveries and webhooks of an erased member.
type Eraser struct {
	Store    *store.Store
	Webhooks WebhookEraser
	Cache    Forgetter
}

// Erase implements sources.Eraser (idempotent).
func (e *Eraser) Erase(ctx context.Context, userID string) error {
	byUser := bson.D{{Key: "user_id", Value: userID}}
	for _, c := range []*mongo.Collection{e.Store.Notifications, e.Store.Preferences, e.Store.Deliveries} {
		if _, err := c.DeleteMany(ctx, byUser); err != nil {
			return err
		}
	}
	if err := e.Store.ForgetCreator(ctx, userID); err != nil {
		return err
	}
	if _, err := e.Webhooks.EraseOwner(ctx, userID); err != nil {
		return err
	}
	if e.Cache != nil {
		e.Cache.Forget(userID)
	}
	return e.Store.Audit(ctx, store.Record(ctx, "notifications.member.erase", arn.New("members", arn.Wildcard, "member", userID).String()))
}
