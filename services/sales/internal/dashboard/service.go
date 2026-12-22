package dashboard

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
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
	newest := func(limit int64) *options.FindOptionsBuilder {
		return options.Find().SetSort(store.By("_id", -1)).SetLimit(limit)
	}
	orders, err := store.Find[order.Order](ctx, s.Store.Orders, store.InScope(mongox.NotDeleted(store.Where("site_id", site)), sc, true), newest(MaxOrders))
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
		by := store.By("order_id", store.In(ids))
		var errs [4]error
		d.Items, errs[0] = store.Find[production.Item](ctx, s.Store.Items, by, options.Find().SetLimit(production.MaxItemsPerOrder*MaxRows))
		d.Tasks, errs[1] = store.Find[production.Task](ctx, s.Store.Tasks, by, options.Find().SetLimit(production.MaxItemsPerOrder*MaxRows*10))
		d.Links, errs[2] = store.Find[purchasing.Link](ctx, s.Store.Links, mongox.NotDeleted(by))
		d.Events, errs[3] = store.Find[production.Event](ctx, s.Store.ItemEvents, by, newest(ActivitySize))
		if err := errors.Join(errs[:]...); err != nil {
			return Overview{}, store.Unavailable(err)
		}
	}
	return Build(d), nil
}
