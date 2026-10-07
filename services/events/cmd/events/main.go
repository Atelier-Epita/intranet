// Command events serves the calendar: events, recurrences, public and per-user ICS feeds,
// pushes public events to Google Calendar and applies member erasures.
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
	"github.com/Atelier-Epita/intranet/services/events/internal/api"
	"github.com/Atelier-Epita/intranet/services/events/internal/config"
	"github.com/Atelier-Epita/intranet/services/events/internal/erasure"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
	"github.com/Atelier-Epita/intranet/services/events/internal/gcal"
	"github.com/Atelier-Epita/intranet/services/events/internal/store"
	"github.com/Atelier-Epita/intranet/services/events/internal/token"
)

func main() {
	if err := run(); err != nil {
		slog.Error("events stopped", "err", err)
		os.Exit(1)
	}
}

func calendar(ctx context.Context, cfg config.Config, log *slog.Logger) (gcal.Calendar, error) {
	if !cfg.Google.Enabled() {
		log.Warn("google calendar not configured: using fake calendar")
		return gcal.NewFake(log), nil
	}
	return gcal.NewGoogle(ctx, cfg.Google.SAJSONFile, cfg.Google.CalendarID)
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
	cal, err := calendar(ctx, cfg, log)
	if err != nil {
		return err
	}
	tz, _ := time.LoadLocation(cfg.DefaultTimezone) // validated by config.Load
	events := &event.Service{Store: st, DefaultTZ: cfg.DefaultTimezone, PurgeDelay: cfg.PurgeDelay}
	syncer := &gcal.Syncer{Store: st, Calendar: cal, Log: log}
	tokens := &token.Service{Store: st, PublicURL: cfg.PublicURL}

	kcfg := kafkax.Config{Brokers: cfg.KafkaBrokers, ClientID: cfg.Service}
	producer, err := kafkax.NewProducer(kcfg)
	if err != nil {
		return err
	}
	defer producer.Close()
	cons, err := kafkax.NewConsumer(kcfg, "events-gcal", []string{event.Topic}, syncer.Handler(), log)
	if err != nil {
		return err
	}
	eraser := erasure.Eraser{Tokens: tokens, Events: events}
	erasures, err := kafkax.NewConsumer(kcfg, erasure.Group, []string{erasure.Topic}, erasure.Handler(eraser, log), log)
	if err != nil {
		return err
	}

	srv := httpx.New(cfg.Common, log)
	srv.AddCheck("mongo", mongox.Ping(client))
	srv.AddCheck("kafka", producer.Ping)
	srv.Engine.Use(principal.Middleware(verifier))
	(&api.Handler{
		Events: events, Tokens: tokens, Sync: syncer,
		Authz: authzclient.New(cfg.AuthzURL), Signer: signer,
		Feed: api.Feed{Name: cfg.CalendarName, Host: cfg.Host(), TZ: tz},
	}).Register(srv.Engine)

	g, ctx := errgroup.WithContext(ctx)
	svcCtx := gcal.ServiceContext(ctx)
	g.Go(func() error { return srv.Run(ctx) })
	g.Go(func() error { return outbox.NewRelay(db, producer, log).Run(ctx) })
	g.Go(func() error { return cons.Run(ctx) })
	g.Go(func() error { return erasures.Run(ctx) })
	g.Go(func() error {
		lease.RunEvery(svcCtx, lease.New(db, "events-purge", 2*cfg.PurgeInterval), cfg.PurgeInterval, log,
			func(ctx context.Context) error {
				n, err := events.PurgeDue(ctx)
				if n > 0 {
					log.InfoContext(ctx, "events purged", "count", n)
				}
				return err
			})
		return nil
	})
	g.Go(func() error {
		every := cfg.Google.ReconcileInterval
		lease.RunEvery(svcCtx, lease.New(db, "events-gcal-reconcile", 2*every), every, log,
			func(ctx context.Context) error {
				_, err := syncer.SyncAll(ctx)
				return err
			})
		return nil
	})
	return g.Wait()
}
