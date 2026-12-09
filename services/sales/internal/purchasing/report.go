package purchasing

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// load reads the items and links of an order.
func (s *Service) load(ctx context.Context, orderID string) ([]production.Item, []Link, error) {
	items, err := store.Find[production.Item](ctx, s.Store.Items, bson.D{{Key: "order_id", Value: orderID}})
	if err != nil {
		return nil, nil, store.Unavailable(err)
	}
	links, err := s.Links(ctx, orderID)
	return items, links, err
}

// Trace returns the trace of an order.
func (s *Service) Trace(ctx context.Context, o order.Order) (Trace, error) {
	items, links, err := s.load(ctx, o.ID)
	if err != nil {
		return Trace{}, err
	}
	return Build(o, items, links), nil
}

// Margin returns the margin of an order.
func (s *Service) Margin(ctx context.Context, o order.Order) (Margin, error) {
	items, links, err := s.load(ctx, o.ID)
	if err != nil {
		return Margin{}, err
	}
	return Compute(o, items, links), nil
}
