package inbox

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/store"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/webhooks"
)

// Eraser removes the notifications, preferences, deliveries and webhooks of an erased member.
type Eraser struct {
	Store    *store.Store
	Webhooks *webhooks.Service
}

// Erase implements sources.Eraser (idempotent).
func (e *Eraser) Erase(ctx context.Context, userID string) error {
	byUser := bson.D{{Key: "user_id", Value: userID}}
	for _, c := range []*mongo.Collection{e.Store.Notifications, e.Store.Preferences, e.Store.Deliveries, e.Store.Creators} {
		if _, err := c.DeleteMany(ctx, byUser); err != nil {
			return err
		}
	}
	if err := e.Webhooks.EraseOwner(ctx, userID); err != nil {
		return err
	}
	rec := e.Store.Record(ctx, "notifications.member.erase", arn.New("members", arn.Wildcard, "member", userID).String())
	return e.Store.Enqueue(ctx, docstore.Effects{Audit: []audit.Record{rec}})
}
