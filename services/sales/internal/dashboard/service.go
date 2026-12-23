package dashboard

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/purchasing"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// Service reads the data of the dashboard.
type Service struct {
	Store *store.Store
	Clock clock.Func
}

// Overview computes the dashboard of the orders within the scope (a site filter narrows it).
func (s *Service) Overview(ctx context.Context, sc authzclient.Scope, site string) (Overview, error) {
	orders, err := store.Find[order.Order](ctx, s.Store.Orders, store.InScope(mongox.NotDeleted(store.Where("site_id", site)), sc, true),
		options.Find().SetSort(store.By("_id", -1)).SetLimit(MaxOrders))
	if err != nil {
		return Overview{}, err
	}
	d := Data{Orders: orders, Today: s.Clock.Now().Format(time.DateOnly)}
	var ids []string
	for _, o := range orders {
		if o.CanProduce() {
			ids = append(ids, o.ID)
		}
	}
	if len(ids) > 0 {
		d.Links, err = store.Find[purchasing.Link](ctx, s.Store.Links, mongox.NotDeleted(store.By("order_id", store.In(ids))))
		if err != nil {
			return Overview{}, err
		}
	}
	return Build(d), nil
}
