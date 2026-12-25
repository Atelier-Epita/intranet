// Command projects serves projects (lifecycle, needs, products, costs, presets) and the production of
// what they sold, provisions their default roles in authz and keeps their member lists in sync.
package main

import (
	"context"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/service"
	"github.com/Atelier-Epita/intranet/services/projects/internal/api"
	"github.com/Atelier-Epita/intranet/services/projects/internal/clients"
	"github.com/Atelier-Epita/intranet/services/projects/internal/config"
	"github.com/Atelier-Epita/intranet/services/projects/internal/consumer"
	"github.com/Atelier-Epita/intranet/services/projects/internal/preset"
	"github.com/Atelier-Epita/intranet/services/projects/internal/production"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/salesapi"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
	"github.com/Atelier-Epita/intranet/services/projects/internal/work"
)

func main() { service.Main("projects", run) }

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	signer, err := principal.NewSigner(cfg.SigningKey)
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

	projects := &project.Service{Store: st, PurgeDelay: cfg.PurgeDelay, Log: app.Log, Roles: clients.NewAuthz(cfg.AuthzURL, signer)}
	works := &work.Service{Store: st, Log: app.Log, Inventory: clients.NewInventory(cfg.InventoryURL)}
	presets := &preset.Service{Store: st}
	if err := presets.Seed(ctx); err != nil {
		return err
	}
	prod := &production.Service{Store: st, Sales: salesapi.New(cfg.SalesURL), Needs: works, PublicURL: cfg.PublicURL, Log: app.Log}
	importer := &production.Importer{Production: prod, Sales: salesapi.NewImport(cfg.SalesURL, signer), Projects: projects}
	if err := importer.Prepare(ctx); err != nil {
		return err
	}
	(&api.Handler{Projects: projects, Work: works, Presets: presets, Production: prod, Authz: authzclient.New(cfg.AuthzURL)}).
		Register(app.Server.Engine)

	app.Consume(consumer.Group, consumer.Topics, consumer.Handler(projects, prod, app.Log))
	app.Every("projects-provision", cfg.ProvisionInterval, "project roles provisioned", projects.ProvisionDue)
	app.Every("projects-keys", cfg.ProvisionInterval, "keys of deleted projects revoked", projects.RevokeKeysDue)
	app.Every("projects-purge", cfg.PurgeInterval, "projects purged", projects.PurgeDue)
	app.Every("projects-production-import", cfg.ImportInterval, "production imported from sales", importer.Run)
	return app.Run(ctx)
}
