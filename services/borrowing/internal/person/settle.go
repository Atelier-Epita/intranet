package person

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// SettleHeld starts the retention of persons left without retention dates although none of
// their sheets is unresolved any more (a failed Settle after a return or a cancellation).
func (s *Service) SettleHeld(ctx context.Context) (int, error) {
	cur, err := mongox.Primary(s.Store.Persons).Find(ctx, bson.D{
		{Key: "shred_at", Value: bson.D{{Key: "$exists", Value: false}}},
		{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{StatusActive, StatusArchived}}}},
	}, options.Find().SetLimit(jobBatch).SetProjection(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return 0, unavailable(err)
	}
	var ps []struct {
		ID string `bson:"_id"`
	}
	if err := cur.All(ctx, &ps); err != nil {
		return 0, unavailable(err)
	}
	n, errs := 0, []error{}
	for _, p := range ps {
		held, err := s.Unresolved(ctx, p.ID)
		if err != nil || held > 0 {
			errs = append(errs, err)
			continue
		}
		if err := s.Settle(ctx, p.ID); err != nil {
			errs = append(errs, err)
			continue
		}
		n++
	}
	return n, errors.Join(errs...)
}
