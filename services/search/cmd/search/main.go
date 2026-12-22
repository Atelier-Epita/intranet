// Command search serves the main search bar: it indexes the domain resources in OpenSearch from
// the Kafka events and answers ACL-filtered fuzzy queries.
package main

import (
	"context"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/lease"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/service"
	"github.com/Atelier-Epita/intranet/services/search/internal/api"
	"github.com/Atelier-Epita/intranet/services/search/internal/backfill"
	"github.com/Atelier-Epita/intranet/services/search/internal/config"
	"github.com/Atelier-Epita/intranet/services/search/internal/index"
	"github.com/Atelier-Epita/intranet/services/search/internal/indexer"
	"github.com/Atelier-Epita/intranet/services/search/internal/model"
	"github.com/Atelier-Epita/intranet/services/search/internal/sources"
	"github.com/Atelier-Epita/intranet/services/search/internal/store"
)

func main() { service.Main("search", run) }

func run(ctx context.Context) error {
	cfg, err := config.Load()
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
	app, err := service.Start(ctx, cfg.Backend)
	if err != nil {
		return err
	}
	defer app.Close()
	jobs := store.New(app.Mongo, app.DB)
	created, err := idx.Ensure(ctx)
	if err != nil {
		return err
	}
	if created {
		app.Log.Info("search index created: backfill requested", "index", cfg.IndexName)
		if _, err := jobs.Request(principal.ServiceContext(ctx, model.Service)); err != nil {
			return err
		}
	}

	src := sources.New(cfg.Upstreams, signer, cfg.FetchTimeout)
	app.Server.AddCheck("opensearch", idx.Ping)
	(&api.Handler{Index: idx, Jobs: jobs, Authz: authzclient.New(cfg.AuthzURL)}).Register(app.Server.Engine)

	app.Consume(indexer.Group, indexer.Topics, (&indexer.Handler{Fetcher: src, Store: idx, Log: app.Log}).Handle)
	bf := &backfill.Backfill{Lister: src, Writer: idx, Jobs: jobs, Types: model.Types, Log: app.Log}
	app.Go(func(ctx context.Context) error {
		// A backfill may last much longer than the interval between two checks.
		lease.RunEvery(principal.ServiceContext(ctx, model.Service), lease.New(app.DB, "search-reindex", 2*time.Hour),
			cfg.ReindexInterval, app.Log, func(ctx context.Context) error {
				n, err := bf.Run(ctx)
				if n > 0 {
					app.Log.InfoContext(ctx, "search backfill done", "count", n)
				}
				return err
			})
		return nil
	})
	return app.Run(ctx)
}
