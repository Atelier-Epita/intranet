package catalog

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// MigratePriceDeltas replaces the former price difference of the variants by a price of their own,
// so that nothing sold changes price. It returns how many products changed.
func (s *Service) MigratePriceDeltas(ctx context.Context) (int, error) {
	const field = "price_delta_cents"
	ps, err := store.Find[struct {
		ID         string   `bson:"_id"`
		Version    int64    `bson:"version"`
		PriceCents int64    `bson:"price_cents"`
		Variants   []bson.M `bson:"variants"`
	}](ctx, mongox.Primary(s.Store.Products), store.By("variants."+field, store.By("$exists", true)))
	if err != nil {
		return 0, err
	}
	n := 0
	for _, p := range ps {
		for _, v := range p.Variants {
			var delta int64
			switch d := v[field].(type) {
			case int64:
				delta = d
			case int32:
				delta = int64(d)
			}
			if delta != 0 {
				v["pricing"] = PriceRule{Mode: PriceFixed, Value: p.PriceCents + delta}
			}
			v["price_cents"] = p.PriceCents + delta
			delete(v, field)
		}
		// The version guards against another instance doing the same.
		res, err := s.Store.Products.UpdateOne(ctx, bson.D{{Key: "_id", Value: p.ID}, {Key: "version", Value: p.Version}},
			bson.D{{Key: "$set", Value: store.By("variants", p.Variants)}, {Key: "$inc", Value: store.By("version", 1)}})
		if err != nil {
			return n, store.Unavailable(err)
		}
		n += int(res.ModifiedCount)
	}
	return n, nil
}
