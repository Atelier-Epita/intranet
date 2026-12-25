package issue

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// OfUser returns up to limit issues reported by a user after the given ID.
func (s *Service) OfUser(ctx context.Context, userID, after string, limit int) ([]Issue, error) {
	out, err := mongox.Page[Issue](ctx, s.Store.Issues, bson.D{{Key: "reported_by", Value: userID}}, after, limit)
	return out, unavailable(err)
}
