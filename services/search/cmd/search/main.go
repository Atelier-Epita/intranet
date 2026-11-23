// Command search serves the main search bar: it indexes the domain resources in OpenSearch from
// the Kafka events and answers ACL-filtered fuzzy queries.
package main

import (
	"context"
	"log/slog"
	"net/http"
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
	"github.com/Atelier-Epita/intranet/services/search/internal/api"
	"github.com/Atelier-Epita/intranet/services/search/internal/backfill"
	"github.com/Atelier-Epita/intranet/services/search/internal/config"
	"github.com/Atelier-Epita/intranet/services/search/internal/index"
	"github.com/Atelier-Epita/intranet/services/search/internal/indexer"
	"github.com/Atelier-Epita/intranet/services/search/internal/model"
	"github.com/Atelier-Epita/intranet/services/search/internal/sources"
	"github.com/Atelier-Epita/intranet/services/search/internal/store"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	err := run(ctx)
	stop()
	if err != nil {
		slog.Error("search stopped", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logging.New(cfg.Service, cfg.LogLevel)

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
	jobs := store.New(client, db)
	verifier, err := principal.NewVerifier(cfg.PrincipalKey)
	if err != nil {
		return err
	}
	signer, err := principal.NewSigner(cfg.SigningKey)
	if err != nil {
		return err
	}
	idx, err := index.New(cfg.OpenSearchURL, cfg.IndexName)
	if err != nil {
		return err
	}
	svc := principal.WithContext(ctx, principal.Principal{ID: model.Service, Kind: principal.KindService})
	created, err := idx.Ensure(ctx)
	if err != nil {
		return err
	}
	if created {
		log.Info("search index created: backfill requested", "index", cfg.IndexName)
		if _, err := jobs.Request(svc); err != nil {
			return err
		}
	}

	src := &sources.Client{HTTP: &http.Client{Timeout: cfg.FetchTimeout}, Signer: signer}
	reg := sources.Registry(cfg.Upstreams)
	h := &indexer.Handler{Fetcher: indexer.SourceFetcher{Client: src, Sources: reg}, Store: idx, Log: log, Now: time.Now}
	bf := &backfill.Backfill{Lister: backfill.SourceLister{Client: src, Sources: reg}, Writer: idx, Jobs: jobs,
		Types: model.Types, Log: log, Now: time.Now}

	producer, err := kafkax.NewProducer(kafkax.Config{Brokers: cfg.KafkaBrokers, ClientID: cfg.Service})
	if err != nil {
		return err
	}
	defer producer.Close()
	consumer, err := kafkax.NewConsumer(kafkax.Config{Brokers: cfg.KafkaBrokers, ClientID: cfg.Service},
		indexer.Group, indexer.Topics, h.Handle, log)
	if err != nil {
		return err
	}

	srv := httpx.New(cfg.Common, log)
	srv.AddCheck("mongo", mongox.Ping(client))
	srv.AddCheck("kafka", producer.Ping)
	srv.AddCheck("opensearch", idx.Ping)
	srv.Engine.Use(principal.Middleware(verifier))
	(&api.Handler{Index: idx, Jobs: jobs, Authz: authzclient.New(cfg.AuthzURL)}).Register(srv.Engine)

	g, ctx := errgroup.WithContext(ctx)
	svc = principal.WithContext(ctx, principal.Principal{ID: model.Service, Kind: principal.KindService})
	g.Go(func() error { return srv.Run(ctx) })
	g.Go(func() error { return outbox.NewRelay(db, producer, log).Run(ctx) })
	g.Go(func() error { return consumer.Run(ctx) })
	g.Go(func() error {
		lease.RunEvery(svc, lease.New(db, "search-reindex", 2*time.Hour), cfg.ReindexInterval, log, func(ctx context.Context) error {
			n, err := bf.Run(ctx)
			if n > 0 {
				log.InfoContext(ctx, "search backfill done", "count", n)
			}
			return err
		})
		return nil
	})
	return g.Wait()
}
