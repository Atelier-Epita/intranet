// Command files serves file uploads (conversion, sanitisation), metadata and presigned download URLs.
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
	"github.com/Atelier-Epita/intranet/services/files/internal/api"
	"github.com/Atelier-Epita/intranet/services/files/internal/config"
	"github.com/Atelier-Epita/intranet/services/files/internal/consumer"
	"github.com/Atelier-Epita/intranet/services/files/internal/delegate"
	"github.com/Atelier-Epita/intranet/services/files/internal/file"
	"github.com/Atelier-Epita/intranet/services/files/internal/media"
	"github.com/Atelier-Epita/intranet/services/files/internal/storage"
	"github.com/Atelier-Epita/intranet/services/files/internal/store"
)

func main() {
	if err := run(); err != nil {
		slog.Error("files stopped", "err", err)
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
	blobs := storage.New(cfg.S3, cfg.Bucket)
	svc := &file.Service{
		Store: st, Blobs: blobs, Authz: authzclient.New(cfg.AuthzURL), MaxBytes: cfg.MaxBytes,
		Delegate: delegate.New(cfg.Delegates, cfg.DelegateTimeout),
		Limits:   media.Limits{MaxDimension: cfg.MaxImageDimension, ThumbDimension: cfg.ThumbDimension, MaxPixels: cfg.MaxPixels},
		URLTTL:   cfg.URLTTL, PurgeDelay: cfg.PurgeDelay, Workers: cfg.ConvertWorkers, Log: log,
	}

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
	cons, err := kafkax.NewConsumer(kcfg, "files", consumer.Topics, consumer.Handler(svc, log), log)
	if err != nil {
		return err
	}

	srv := httpx.New(cfg.Common, log)
	srv.AddCheck("mongo", mongox.Ping(client))
	srv.AddCheck("kafka", producer.Ping)
	srv.AddCheck("s3", blobs.Ping)
	srv.Engine.Use(principal.Middleware(verifier))
	(&api.Handler{Files: svc, MaxBytes: cfg.MaxBytes}).Register(srv.Engine)

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return srv.Run(ctx) })
	g.Go(func() error { return outbox.NewRelay(db, producer, log).Run(ctx) })
	g.Go(func() error { return cons.Run(ctx) })
	g.Go(func() error {
		lease.RunEvery(ctx, lease.New(db, "files-purge", 2*cfg.PurgeInterval), cfg.PurgeInterval, log, func(ctx context.Context) error {
			n, err := svc.PurgeDue(file.ServiceContext(ctx))
			if n > 0 {
				log.InfoContext(ctx, "files purged", "count", n)
			}
			return err
		})
		return nil
	})
	return g.Wait()
}
