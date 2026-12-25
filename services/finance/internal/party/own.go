package party

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// OfUser returns a page of the parties linked to a user, decrypted. The deleted ones are included until
// they are erased: their identity is still held.
func (s *Service) OfUser(ctx context.Context, userID, after string, limit int) ([]Party, error) {
	ps, err := store.Page[Party](ctx, s.coll(), bson.D{{Key: "user_id", Value: userID}}, after, limit)
	if err != nil {
		return nil, err
	}
	for i, p := range ps {
		if ps[i], err = s.open(ctx, p); err != nil {
			return nil, err
		}
	}
	return ps, nil
}
