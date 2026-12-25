// Command devices serves the machine integrations: device registry and credentials, the agent API,
// label print routing, Moonraker synchronisation and manual job logs.
package main

import (
	"context"
	"errors"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/cryptox/barbican"
	"github.com/Atelier-Epita/intranet/pkg/lease"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/service"
	"github.com/Atelier-Epita/intranet/services/devices/internal/api"
	"github.com/Atelier-Epita/intranet/services/devices/internal/clients"
	"github.com/Atelier-Epita/intranet/services/devices/internal/config"
	"github.com/Atelier-Epita/intranet/services/devices/internal/consumer"
	"github.com/Atelier-Epita/intranet/services/devices/internal/device"
	"github.com/Atelier-Epita/intranet/services/devices/internal/job"
	"github.com/Atelier-Epita/intranet/services/devices/internal/moonraker"
	"github.com/Atelier-Epita/intranet/services/devices/internal/printing"
	"github.com/Atelier-Epita/intranet/services/devices/internal/stock"
	"github.com/Atelier-Epita/intranet/services/devices/internal/store"
)

func main() { service.Main("devices", run) }

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	signer, err := principal.NewSigner(cfg.SigningKey)
	if err != nil {
		return err
	}
	kek, err := barbican.Load(ctx, cfg.KEK)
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

	inventory := clients.NewInventory(cfg.InventoryURL, cfg.HTTPTimeout, signer)
	authz := authzclient.New(cfg.AuthzURL)
	poster := &stock.Poster{Inventory: inventory, Authz: authz, DB: app.DB}
	keys := cryptox.NewKeyring(app.DB, kek)
	devices := &device.Service{Store: st, Keys: clients.NewKeys(cfg.AuthzURL, cfg.HTTPTimeout, signer),
		Keyring: keys, OfflineAfter: cfg.OfflineAfter, Log: app.Log}
	jobs := &job.Service{Store: st, Poster: poster, AckTimeout: cfg.AckTimeout, MaxAttempts: cfg.MaxAttempts,
		RunTimeout: cfg.RunTimeout, OfflineAfter: cfg.OfflineAfter}
	prints := &printing.Service{Store: st, Devices: devices, Moonraker: moonraker.New(cfg.HTTPTimeout, false), Poster: poster, Log: app.Log}
	(&api.Handler{Devices: devices, Jobs: jobs, Prints: prints, Labels: inventory,
		ProjectLabels: clients.NewProjects(cfg.ProjectsURL, cfg.HTTPTimeout, signer), LocationLabels: clients.LocationLabels{Inventory: inventory},
		Authz: authz}).Register(app.Server.Engine)

	app.Consume(consumer.Group, consumer.Topics, consumer.Handler(jobs, prints, app.Log))
	app.Every("devices-rewrap", cryptox.RewrapInterval, "data keys rewrapped", keys.Rewrap)
	every(app, "devices-maintenance", cfg.MaintenanceInterval, "device maintenance",
		steps(devices.MarkOffline, jobs.Unroute, jobs.Redeliver, jobs.RetryStock, prints.RetryStock))
	every(app, "devices-moonraker", cfg.MoonrakerInterval, "moonraker prints synchronised", prints.SyncDue)
	return app.Run(ctx)
}

// steps runs every step even when one fails, and adds their counts.
func steps(all ...func(context.Context) (int, error)) func(context.Context) (int, error) {
	return func(ctx context.Context) (int, error) {
		total := 0
		var errs []error
		for _, step := range all {
			n, err := step(ctx)
			total += n
			errs = append(errs, err)
		}
		return total, errors.Join(errs...)
	}
}

// every is app.Every with debug logs: these jobs change something at nearly every run.
func every(app *service.App, name string, interval time.Duration, what string, job func(context.Context) (int, error)) {
	app.Go(func(ctx context.Context) error {
		ctx = principal.ServiceContext(ctx, store.Service)
		lease.RunEvery(ctx, lease.New(app.DB, name, 2*interval), interval, app.Log, func(ctx context.Context) error {
			n, err := job(ctx)
			if n > 0 {
				app.Log.DebugContext(ctx, what, "count", n)
			}
			return err
		})
		return nil
	})
}
