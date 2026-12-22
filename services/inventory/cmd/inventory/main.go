// Command inventory serves items, consumables, locations, maintenance, issues and labels.
package main

import (
	"context"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/service"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/api"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/config"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/custody"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/history"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/issue"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/location"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/maintenance"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/purchases"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/sites"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
)

func main() { service.Main("inventory", run) }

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
	locs := &location.Service{Store: st}
	if err := locs.Seed(ctx, cfg.Sites); err != nil {
		return err
	}
	if n, err := locs.AssignCodes(ctx); err != nil {
		return err
	} else if n > 0 {
		app.Log.Info("location codes assigned", "count", n)
	}
	settings := &sites.Service{Store: st}
	items := &item.Service{Store: st, Locations: locs, Sites: settings, PurgeDelay: cfg.PurgeDelay,
		PublicURL: cfg.PublicURL, Log: app.Log}
	plans := &maintenance.Service{Store: st, Items: items}
	(&api.Handler{
		Items: items, Locations: locs, Sites: settings, Maintenance: plans,
		Issues: &issue.Service{Store: st, Items: items}, History: &history.Service{Store: st},
		Authz: authzclient.New(cfg.AuthzURL),
	}).Register(app.Server.Engine)

	app.Consume(custody.Group, []string{cfg.CustodyTopic}, custody.Handler(items, app.Log))
	app.Consume(purchases.Group, []string{cfg.PurchaseTopic}, purchases.Handler(items, app.Log))
	app.Every("inventory-purge", cfg.PurgeInterval, "items purged", items.PurgeDue)
	app.Every("inventory-maintenance", cfg.MaintenanceInterval, "maintenance tasks opened", plans.Generate)
	return app.Run(ctx)
}
