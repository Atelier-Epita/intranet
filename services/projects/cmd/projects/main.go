// Command projects serves projects (lifecycle, needs, products, costs), provisions their default
// roles in authz and keeps their member lists in sync.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/pkg/lease"
	"github.com/Atelier-Epita/intranet/pkg/logging"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/telemetry"
	"github.com/Atelier-Epita/intranet/services/projects/internal/api"
	"github.com/Atelier-Epita/intranet/services/projects/internal/clients"
	"github.com/Atelier-Epita/intranet/services/projects/internal/config"
	"github.com/Atelier-Epita/intranet/services/projects/internal/consumer"
	"github.com/Atelier-Epita/intranet/services/projects/internal/order"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
	"github.com/Atelier-Epita/intranet/services/projects/internal/work"
)

func main() {
	if err := run(); err != nil {
		slog.Error("projects stopped", "err", err)
		os.Exit(1)
	}
}

// every runs job under a lease every interval, logging the count it returns.
func every(ctx context.Context, l *lease.Lease, interval time.Duration, log *slog.Logger, what string, job func(context.Context) (int, error)) {
	lease.RunEvery(ctx, l, interval, log, func(ctx context.Context) error {
		n, err := job(ctx)
		if n > 0 {
			log.InfoContext(ctx, what, "count", n)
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
	verifier, err := principal.NewVerifier(cfg.PrincipalKey)
	if err != nil {
		return err
	}
	signer, err := principal.NewSigner(cfg.SigningKey)
	if err != nil {
		return err
	}
	hc := clients.NewHTTP(10 * time.Second)
	projects := &project.Service{
		Store: st, PurgeDelay: cfg.PurgeDelay, Log: log,
		Roles: &clients.Authz{BaseURL: cfg.AuthzURL, HTTP: hc, Signer: signer},
	}
	works := &work.Service{Store: st, Log: log, Inventory: &clients.Inventory{BaseURL: cfg.InventoryURL, HTTP: hc}}

	kcfg := kafkax.Config{Brokers: cfg.KafkaBrokers, ClientID: cfg.Service}
	producer, err := kafkax.NewProducer(kcfg)
	if err != nil {
		return err
	}
	defer producer.Close()
	cons, err := kafkax.NewConsumer(kcfg, consumer.Group, consumer.Topics, consumer.Handler(projects, log), log)
	if err != nil {
		return err
	}

	srv := httpx.New(cfg.Common, log)
	srv.AddCheck("mongo", mongox.Ping(client))
	srv.AddCheck("kafka", producer.Ping)
	srv.Engine.Use(principal.Middleware(verifier))
	(&api.Handler{Projects: projects, Work: works, Orders: &order.Service{Store: st}, Authz: authzclient.New(cfg.AuthzURL)}).Register(srv.Engine)

	g, ctx := errgroup.WithContext(ctx)
	svc := principal.WithContext(ctx, principal.Principal{ID: clients.ServiceID, Kind: principal.KindService})
	g.Go(func() error { return srv.Run(ctx) })
	g.Go(func() error { return outbox.NewRelay(db, producer, log).Run(ctx) })
	g.Go(func() error { return cons.Run(ctx) })
	g.Go(func() error {
		every(svc, lease.New(db, "projects-provision", 2*cfg.ProvisionInterval), cfg.ProvisionInterval, log,
			"project roles provisioned", projects.ProvisionDue)
		return nil
	})
	g.Go(func() error {
		every(svc, lease.New(db, "projects-purge", 2*cfg.PurgeInterval), cfg.PurgeInterval, log,
			"projects purged", projects.PurgeDue)
		return nil
	})
	return g.Wait()
}
