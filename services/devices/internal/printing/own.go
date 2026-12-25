package printing

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
)

// OfUser returns a page of the prints attributed to a user, on any device, newest first.
func (s *Service) OfUser(ctx context.Context, userID, before string, limit int) ([]model.Print, error) {
	ps, err := mongox.PageDesc[model.Print](ctx, s.Store.Prints, bson.D{{Key: "user_id", Value: userID}}, before, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return ps, nil
}
