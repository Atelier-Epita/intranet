// Command sales serves the sales catalogue (categories, attribute schemas, products, assets),
// the promotions, the orders with their finance documents and the production items of the
// orders, and purges the soft-deleted catalogue entries.
package main

import (
	"context"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/service"
	"github.com/Atelier-Epita/intranet/services/sales/internal/api"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/clients"
	"github.com/Atelier-Epita/intranet/services/sales/internal/config"
	"github.com/Atelier-Epita/intranet/services/sales/internal/consumer"
	"github.com/Atelier-Epita/intranet/services/sales/internal/dashboard"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
	"github.com/Atelier-Epita/intranet/services/sales/internal/promotion"
	"github.com/Atelier-Epita/intranet/services/sales/internal/purchasing"
	"github.com/Atelier-Epita/intranet/services/sales/internal/stock"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

func main() { service.Main("sales", run) }

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	app, err := service.Start(ctx, cfg.Backend)
	if err != nil {
		return err
	}
	defer app.Close()
	st := store.New(app.Mongo, app.DB)
	if err := st.EnsureIndexes(ctx); err != nil {
		return err
	}
	finance, projects := clients.NewFinance(cfg.FinanceURL), clients.NewProjects(cfg.ProjectsURL)
	cat := &catalog.Service{Store: st, PurgeDelay: cfg.PurgeDelay}
	promos := &promotion.Service{Store: st}
	orders := &order.Service{Store: st, Catalog: cat, Promotions: promos, Finance: finance, Location: cfg.Timezone}
	if n, err := orders.MigrateQuoteStatus(ctx); err != nil {
		return err
	} else if n > 0 {
		app.Log.InfoContext(ctx, "accepted quotes renamed to signed on orders", "count", n)
	}
	prod := &production.Service{Store: st, Orders: orders, Projects: projects, PublicURL: cfg.PublicURL}
	buying := &purchasing.Service{Store: st, Production: prod, Purchases: finance}
	(&api.Handler{
		Catalog: cat, Promotions: promos, Orders: orders, Production: prod, Purchasing: buying,
		Dashboard: &dashboard.Service{Store: st},
		Stock:     &stock.Service{Store: st, Inventory: clients.NewInventory(cfg.InventoryURL), Projects: projects, Purchasing: buying},
		Authz:     authzclient.New(cfg.AuthzURL),
	}).Register(app.Server.Engine)

	app.Consume(consumer.Group, consumer.Topics, consumer.Handler(orders, app.Log))
	app.Every("sales-purge", cfg.PurgeInterval, "catalogue entries purged", cat.PurgeDue)
	return app.Run(ctx)
}
