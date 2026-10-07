// Command bank-sync synchronises bank accounts and transactions (read-only) from the configured
// providers, tracks consent expiry and publishes imported transactions for finance.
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
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/api"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/bank"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/config"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/store"
)

func main() {
	if err := run(); err != nil {
		slog.Error("bank-sync stopped", "err", err)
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
	providers, err := cfg.Registry()
	if err != nil {
		return err
	}
	log.Info("bank providers enabled", "providers", providers.Names())
	svc := &bank.Service{Store: st, Keys: cryptox.NewKeyring(db, kek), Providers: providers, Settings: cfg.Bank, Log: log}

	producer, err := kafkax.NewProducer(kafkax.Config{Brokers: cfg.KafkaBrokers, ClientID: cfg.Service})
	if err != nil {
		return err
	}
	defer producer.Close()

	srv := httpx.New(cfg.Common, log)
	srv.AddCheck("mongo", mongox.Ping(client))
	srv.AddCheck("kafka", producer.Ping)
	srv.Engine.Use(principal.Middleware(verifier))
	(&api.Handler{Bank: svc, Authz: authzclient.New(cfg.AuthzURL)}).Register(srv.Engine)

	g, ctx := errgroup.WithContext(ctx)
	jobs := principal.WithContext(ctx, principal.Principal{ID: store.Service, Kind: principal.KindService})
	g.Go(func() error { return srv.Run(ctx) })
	g.Go(func() error { return outbox.NewRelay(db, producer, log).Run(ctx) })
	g.Go(func() error {
		every(jobs, lease.New(db, "bank-sync-consents", 2*cfg.ConsentInterval), cfg.ConsentInterval, log,
			"bank consent events published", svc.CheckConsents)
		return nil
	})
	g.Go(func() error {
		every(jobs, lease.New(db, "bank-sync-run", 2*cfg.SyncInterval), cfg.SyncInterval, log,
			"bank transactions imported", svc.SyncDue)
		return nil
	})
	return g.Wait()
}
