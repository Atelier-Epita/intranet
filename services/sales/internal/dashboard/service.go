package dashboard

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
	"github.com/Atelier-Epita/intranet/services/sales/internal/purchasing"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// Service reads the data of the dashboard.
type Service struct {
	Store *store.Store
	Now   func() time.Time
}

func in(ids []string) bson.D { return bson.D{{Key: "$in", Value: ids}} }

// Overview computes the dashboard of the orders within the scope (a site filter narrows it).
func (s *Service) Overview(ctx context.Context, sc authzclient.Scope, site string) (Overview, error) {
	od := bson.D{{Key: "deleted_at", Value: nil}}
	if site != "" {
		od = append(od, bson.E{Key: "site_id", Value: site})
	}
	if f := production.ScopeFilter(sc); f != nil {
		od = bson.D{{Key: "$and", Value: bson.A{od, f}}}
	}
	orders, err := store.Find[order.Order](ctx, s.Store.Orders, od,
		options.Find().SetSort(bson.D{{Key: "_id", Value: -1}}).SetLimit(MaxOrders))
	if err != nil {
		return Overview{}, store.Unavailable(err)
	}
	d := Data{Orders: orders, Today: s.now().Format(time.DateOnly)}
	var ids []string
	for _, o := range orders {
		if Active(o) {
			ids = append(ids, o.ID)
		}
	}
	if len(ids) > 0 {
		if err := s.load(ctx, &d, ids); err != nil {
			return Overview{}, err
		}
	}
	return Build(d), nil
}

func (s *Service) load(ctx context.Context, d *Data, ids []string) error {
	by := bson.D{{Key: "order_id", Value: in(ids)}}
	var err error
	if d.Items, err = store.Find[production.Item](ctx, s.Store.Items, by,
		options.Find().SetLimit(production.MaxItemsPerOrder*MaxRows)); err != nil {
		return store.Unavailable(err)
	}
	if d.Tasks, err = store.Find[production.Task](ctx, s.Store.Tasks, by,
		options.Find().SetLimit(production.MaxItemsPerOrder*MaxRows*10)); err != nil {
		return store.Unavailable(err)
	}
	if d.Links, err = store.Find[purchasing.Link](ctx, s.Store.Links,
		bson.D{{Key: "order_id", Value: in(ids)}, {Key: "deleted_at", Value: nil}}); err != nil {
		return store.Unavailable(err)
	}
	if d.Events, err = store.Find[production.Event](ctx, s.Store.ItemEvents, by,
		options.Find().SetSort(bson.D{{Key: "_id", Value: -1}}).SetLimit(ActivitySize)); err != nil {
		return store.Unavailable(err)
	}
	return nil
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}
