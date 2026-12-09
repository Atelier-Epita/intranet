// Command devices serves the machine integrations: device registry and credentials, the agent API,
// label print routing, Moonraker synchronisation and manual job logs.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/cryptox/barbican"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/pkg/lease"
	"github.com/Atelier-Epita/intranet/pkg/logging"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/telemetry"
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

func main() {
	if err := run(); err != nil {
		slog.Error("devices stopped", "err", err)
		os.Exit(1)
	}
}

func loadKEK(ctx context.Context, s cryptox.KEKSettings) (cryptox.KEK, error) {
	if s.Source == "barbican" {
		return barbican.LoadKEK(ctx, barbican.Config{AuthURL: s.BarbicanAuthURL, CredentialID: s.BarbicanCredID,
			Secret: s.BarbicanSecret, Region: s.BarbicanRegion, SecretID: s.BarbicanSecretID})
	}
	return cryptox.NewAESKEKFromBase64(s.EnvKey)
}

// services wires the domain services.
type services struct {
	devices *device.Service
	jobs    *job.Service
	prints  *printing.Service
	inv     *clients.Inventory
	sales   *clients.Sales
}

func wire(cfg config.Config, st *store.Store, keys *cryptox.Keyring, signer *principal.Signer, log *slog.Logger) services {
	hc := clients.NewHTTP(cfg.HTTPTimeout)
	inv := &clients.Inventory{BaseURL: cfg.InventoryURL, HTTP: hc, Signer: signer}
	poster := &stock.Poster{Inventory: inv}
	devs := &device.Service{Store: st, Keyring: keys, OfflineAfter: cfg.OfflineAfter, Log: log,
		Keys: &clients.Keys{BaseURL: cfg.AuthzURL, HTTP: hc, Signer: signer}}
	return services{
		devices: devs, inv: inv, sales: &clients.Sales{BaseURL: cfg.SalesURL, HTTP: hc, Signer: signer},
		jobs: &job.Service{Store: st, Poster: poster, Notify: &job.Notifier{}, AckTimeout: cfg.AckTimeout,
			MaxAttempts: cfg.MaxAttempts, RunTimeout: cfg.RunTimeout, OfflineAfter: cfg.OfflineAfter, Log: log},
		prints: &printing.Service{Store: st, Devices: devs, Moonraker: moonraker.New(cfg.HTTPTimeout), Poster: poster, Log: log},
	}
}

// maintain runs the presence, redelivery and stock retry steps.
func (s services) maintain(ctx context.Context) (int, error) {
	steps := []func(context.Context) (int, error){s.devices.MarkOffline, s.jobs.Unroute, s.jobs.Redeliver, s.jobs.RetryStock, s.prints.RetryStock}
	total := 0
	var errs []error
	for _, step := range steps {
		n, err := step(ctx)
		total += n
		errs = append(errs, err)
	}
	return total, errors.Join(errs...)
}

// every runs job under a lease every interval, logging the count it returns.
func every(ctx context.Context, l *lease.Lease, interval time.Duration, log *slog.Logger, what string, job func(context.Context) (int, error)) {
	lease.RunEvery(ctx, l, interval, log, func(ctx context.Context) error {
		n, err := job(ctx)
		if n > 0 {
			log.DebugContext(ctx, what, "count", n)
		}
		return err
	})
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logging.New(cfg.Service, cfg.LogLevel)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	shutdown, err := telemetry.Setup(ctx, cfg.Common)
	if err != nil {
		return err
	}
	defer func() { _ = shutdown(context.Background()) }()

	client, db, err := mongox.Connect(ctx, mongox.Config{URI: cfg.MongoURI, Database: cfg.MongoDatabase})
	if err != nil {
		return err
	}
	defer func() { _ = client.Disconnect(context.Background()) }()
	st := store.New(client, db)
	if err := st.EnsureIndexes(ctx); err != nil {
		return err
	}
	kek, err := loadKEK(ctx, cfg.KEK)
	if err != nil {
		return err
	}
	verifier, err := principal.NewVerifier(cfg.PrincipalKey)
	if err != nil {
		return err
	}
	signer, err := principal.NewSigner(cfg.SigningKey)
	if err != nil {
		return err
	}
	svc := wire(cfg, st, cryptox.NewKeyring(db, kek), signer, log)

	kcfg := kafkax.Config{Brokers: cfg.KafkaBrokers, ClientID: cfg.Service}
	producer, err := kafkax.NewProducer(kcfg)
	if err != nil {
		return err
	}
	defer producer.Close()
	cons, err := kafkax.NewConsumer(kcfg, consumer.Group, consumer.Topics, consumer.Handler(svc.jobs, svc.prints, log), log)
	if err != nil {
		return err
	}

	srv := httpx.New(cfg.Common, log)
	srv.AddCheck("mongo", mongox.Ping(client))
	srv.AddCheck("kafka", producer.Ping)
	srv.Engine.Use(principal.Middleware(verifier))
	(&api.Handler{Devices: svc.devices, Jobs: svc.jobs, Prints: svc.prints, Labels: svc.inv, SalesLabels: svc.sales,
		Authz: authzclient.New(cfg.AuthzURL)}).Register(srv.Engine)

	g, ctx := errgroup.WithContext(ctx)
	jobs := principal.WithContext(ctx, principal.Principal{ID: store.Service, Kind: principal.KindService})
	g.Go(func() error { return srv.Run(ctx) })
	g.Go(func() error { return outbox.NewRelay(db, producer, log).Run(ctx) })
	g.Go(func() error { return cons.Run(ctx) })
	g.Go(func() error {
		every(jobs, lease.New(db, "devices-maintenance", 2*cfg.MaintenanceInterval), cfg.MaintenanceInterval, log,
			"device maintenance", svc.maintain)
		return nil
	})
	g.Go(func() error {
		every(jobs, lease.New(db, "devices-moonraker", 2*cfg.MoonrakerInterval), cfg.MoonrakerInterval, log,
			"moonraker prints synchronised", svc.prints.SyncDue)
		return nil
	})
	return g.Wait()
}
