// Command notifications delivers in-app, e-mail, Discord and webhook notifications from the
// platform events, monitoring alerts and broadcasts.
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
	"github.com/Atelier-Epita/intranet/services/notifications/internal/api"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/clients"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/config"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/sources"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/store"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/wiring"
)

func main() {
	if err := run(); err != nil {
		slog.Error("notifications stopped", "err", err)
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
	authz := authzclient.New(cfg.AuthzURL)
	app := wiring.New(cfg, st, cryptox.NewKeyring(db, kek), signer, authz, log)
	if cfg.SMTP.Host == "" {
		log.Warn("SMTP_HOST is empty: e-mail notifications are disabled")
	}

	producer, err := kafkax.NewProducer(kafkax.Config{Brokers: cfg.KafkaBrokers, ClientID: cfg.Service})
	if err != nil {
		return err
	}
	defer producer.Close()
	consumer, err := kafkax.NewConsumer(kafkax.Config{Brokers: cfg.KafkaBrokers, ClientID: cfg.Service},
		sources.Group, sources.Topics, app.Sources.Handle, log)
	if err != nil {
		return err
	}

	srv := httpx.New(cfg.Common, log)
	srv.AddCheck("mongo", mongox.Ping(client))
	srv.AddCheck("kafka", producer.Ping)
	srv.Engine.Use(principal.Middleware(verifier))
	(&api.Handler{Store: st, Inbox: app.Inbox, Prefs: app.Prefs, Webhooks: app.Webhooks, Broadcasts: app.Broadcasts,
		Authz: authz, Tester: app.Hooks, Alerts: app.Alerts, AlertToken: cfg.AlertToken, Now: time.Now}).Register(srv.Engine)

	g, ctx := errgroup.WithContext(ctx)
	jobs := principal.WithContext(ctx, principal.Principal{ID: clients.ServiceID, Kind: principal.KindService})
	g.Go(func() error { return srv.Run(ctx) })
	g.Go(func() error { return outbox.NewRelay(db, producer, log).Run(ctx) })
	g.Go(func() error { return consumer.Run(ctx) })
	g.Go(func() error {
		every(jobs, lease.New(db, "notifications-deliveries", 2*time.Minute), cfg.Delivery.Interval, log,
			"notification deliveries processed", app.Worker.Run)
		return nil
	})
	g.Go(func() error {
		every(jobs, lease.New(db, "notifications-trainings", 2*cfg.TrainingInterval), cfg.TrainingInterval, log,
			"training expiry notifications dispatched", app.Trainings.Run)
		return nil
	})
	return g.Wait()
}
