// Command sales serves the sales catalogue (categories, attribute schemas, products, assets),
// the promotions, the orders with their finance documents and the production items of the
// orders, and purges the soft-deleted catalogue entries.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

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
	"github.com/Atelier-Epita/intranet/services/sales/internal/api"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/config"
	"github.com/Atelier-Epita/intranet/services/sales/internal/consumer"
	"github.com/Atelier-Epita/intranet/services/sales/internal/dashboard"
	"github.com/Atelier-Epita/intranet/services/sales/internal/financeclient"
	"github.com/Atelier-Epita/intranet/services/sales/internal/inventoryclient"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
	"github.com/Atelier-Epita/intranet/services/sales/internal/projectsclient"
	"github.com/Atelier-Epita/intranet/services/sales/internal/promotion"
	"github.com/Atelier-Epita/intranet/services/sales/internal/purchasing"
	"github.com/Atelier-Epita/intranet/services/sales/internal/stock"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

func main() {
	if err := run(); err != nil {
		slog.Error("sales stopped", "err", err)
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
	verifier, err := principal.NewVerifier(cfg.PrincipalKey)
	if err != nil {
		return err
	}
	cat := &catalog.Service{Store: st, PurgeDelay: cfg.PurgeDelay}
	promos := &promotion.Service{Store: st}
	orders := &order.Service{Store: st, Catalog: cat, Promotions: promos, Finance: financeclient.New(cfg.FinanceURL), Location: cfg.Timezone}

	projectsClient := projectsclient.New(cfg.ProjectsURL)
	prod := &production.Service{Store: st, Orders: orders, Catalog: cat, Projects: projectsClient, PublicURL: cfg.PublicURL}

	producer, err := kafkax.NewProducer(kafkax.Config{Brokers: cfg.KafkaBrokers, ClientID: cfg.Service})
	if err != nil {
		return err
	}
	defer producer.Close()

	cons, err := kafkax.NewConsumer(kafkax.Config{Brokers: cfg.KafkaBrokers, ClientID: cfg.Service}, consumer.Group, consumer.Topics,
		consumer.Handler(orders, log), log)
	if err != nil {
		return err
	}

	srv := httpx.New(cfg.Common, log)
	srv.AddCheck("mongo", mongox.Ping(client))
	srv.AddCheck("kafka", producer.Ping)
	srv.Engine.Use(principal.Middleware(verifier))
	buying := &purchasing.Service{Store: st, Production: prod, Purchases: financeclient.New(cfg.FinanceURL)}
	(&api.Handler{Catalog: cat, Promotions: promos, Orders: orders, Production: prod, Purchasing: buying, Dashboard: &dashboard.Service{Store: st}, Stock: &stock.Service{Store: st, Inventory: inventoryclient.New(cfg.InventoryURL), Needs: projectsClient, Links: buying}, Authz: authzclient.New(cfg.AuthzURL)}).Register(srv.Engine)

	g, ctx := errgroup.WithContext(ctx)
	svc := principal.WithContext(ctx, principal.Principal{ID: cfg.Service, Kind: principal.KindService})
	g.Go(func() error { return srv.Run(ctx) })
	g.Go(func() error { return outbox.NewRelay(db, producer, log).Run(ctx) })
	g.Go(func() error { return cons.Run(ctx) })
	g.Go(func() error {
		lease.RunEvery(svc, lease.New(db, "sales-purge", 2*cfg.PurgeInterval), cfg.PurgeInterval, log, func(ctx context.Context) error {
			n, err := cat.PurgeDue(ctx)
			if n > 0 {
				log.InfoContext(ctx, "catalogue entries purged", "count", n)
			}
			return err
		})
		return nil
	})
	return g.Wait()
}
