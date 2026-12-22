// Command projects serves projects (lifecycle, needs, products, costs), provisions their default
// roles in authz and keeps their member lists in sync.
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
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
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
	(&api.Handler{Projects: projects, Work: works, Authz: authzclient.New(cfg.AuthzURL)}).Register(app.Server.Engine)

	app.Consume(consumer.Group, consumer.Topics, consumer.Handler(projects, app.Log))
	app.Every("projects-provision", cfg.ProvisionInterval, "project roles provisioned", projects.ProvisionDue)
	app.Every("projects-purge", cfg.PurgeInterval, "projects purged", projects.PurgeDue)
	return app.Run(ctx)
}
