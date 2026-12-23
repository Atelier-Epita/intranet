package order

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// MigrateQuoteStatus renames the former "accepted" status of the mirrored quotes to "signed", as
// finance does on its side; it returns how many orders changed.
func (s *Service) MigrateQuoteStatus(ctx context.Context) (int64, error) {
	former := bson.D{{Key: "kind", Value: DocQuote}, {Key: "status", Value: "accepted"}}
	res, err := s.Store.Orders.UpdateMany(ctx,
		bson.D{{Key: "documents", Value: bson.D{{Key: "$elemMatch", Value: former}}}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "documents.$[d].status", Value: "signed"}}}, {Key: "$inc", Value: bson.D{{Key: "version", Value: 1}}}},
		options.UpdateMany().SetArrayFilters([]any{bson.D{{Key: "d.kind", Value: DocQuote}, {Key: "d.status", Value: "accepted"}}}))
	if err != nil {
		return 0, err
	}
	return res.ModifiedCount, nil
}
