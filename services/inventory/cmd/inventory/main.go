// Command inventory serves items, consumables, locations, maintenance, issues and labels.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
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

func main() {
	if err := run(); err != nil {
		slog.Error("inventory stopped", "err", err)
		os.Exit(1)
	}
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
	locs := &location.Service{Store: st}
	if err := locs.Seed(ctx, cfg.Sites); err != nil {
		return err
	}
	siteSvc := &sites.Service{Store: st}
	items := &item.Service{Store: st, Locations: locs, Alerts: siteSvc, PurgeDelay: cfg.PurgeDelay,
		PublicURL: cfg.PublicURL, Log: log}
	plans := &maintenance.Service{Store: st, Items: items}

	verifier, err := principal.NewVerifier(cfg.PrincipalKey)
	if err != nil {
		return err
	}
	kcfg := kafkax.Config{Brokers: cfg.KafkaBrokers, ClientID: cfg.Service}
	producer, err := kafkax.NewProducer(kcfg)
	if err != nil {
		return err
	}
	defer producer.Close()
	cons, err := kafkax.NewConsumer(kcfg, "inventory-custody", []string{cfg.CustodyTopic}, custody.Handler(items, log), log)
	if err != nil {
		return err
	}
	receipts, err := kafkax.NewConsumer(kcfg, purchases.Group, []string{cfg.PurchaseTopic}, purchases.Handler(items, log), log)
	if err != nil {
		return err
	}

	srv := httpx.New(cfg.Common, log)
	srv.AddCheck("mongo", mongox.Ping(client))
	srv.AddCheck("kafka", producer.Ping)
	srv.Engine.Use(principal.Middleware(verifier))
	(&api.Handler{
		Items: items, Locations: locs, Sites: siteSvc, Maintenance: plans,
		Issues: &issue.Service{Store: st, Items: items}, History: &history.Service{Store: st},
		Authz: authzclient.New(cfg.AuthzURL),
	}).Register(srv.Engine)

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return srv.Run(ctx) })
	g.Go(func() error { return outbox.NewRelay(db, producer, log).Run(ctx) })
	g.Go(func() error { return cons.Run(ctx) })
	g.Go(func() error { return receipts.Run(ctx) })
	g.Go(func() error {
		every(ctx, db, "inventory-purge", cfg.PurgeInterval, log, items.PurgeDue)
		return nil
	})
	g.Go(func() error {
		every(ctx, db, "inventory-maintenance", cfg.MaintenanceInterval, log, plans.Generate)
		return nil
	})
	return g.Wait()
}

// every runs a counting job on one replica at a time.
func every(ctx context.Context, db *mongo.Database, name string, interval time.Duration, log *slog.Logger, job func(context.Context) (int, error)) {
	lease.RunEvery(ctx, lease.New(db, name, 2*interval), interval, log, func(ctx context.Context) error {
		n, err := job(ctx)
		if n > 0 {
			log.InfoContext(ctx, name, "count", n)
		}
		return err
	})
}
