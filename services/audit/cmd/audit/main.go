// Command audit consumes audit records from Kafka, stores them in immudb and serves the audit API.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/sync/errgroup"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/pkg/logging"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/telemetry"
	"github.com/Atelier-Epita/intranet/services/audit/internal/api"
	"github.com/Atelier-Epita/intranet/services/audit/internal/config"
	"github.com/Atelier-Epita/intranet/services/audit/internal/consumer"
	"github.com/Atelier-Epita/intranet/services/audit/internal/store"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	err := run(ctx)
	stop()
	if err != nil {
		slog.Error("audit stopped", "err", err)
		os.Exit(1)
	}
}

// run wires the service from env vars and serves until ctx is cancelled.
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

	st, err := store.Open(ctx, store.Options{
		Address: cfg.ImmudbAddress, Port: cfg.ImmudbPort, User: cfg.ImmudbUser,
		Password: cfg.ImmudbPassword, Database: cfg.ImmudbDatabase, StateDir: cfg.ImmudbStateDir, Logger: log,
	})
	if err != nil {
		return err
	}
	defer func() { _ = st.Close(context.Background()) }()

	verifier, err := principal.NewVerifier(cfg.PrincipalKey)
	if err != nil {
		return err
	}
	cons, err := kafkax.NewConsumer(kafkax.Config{Brokers: cfg.KafkaBrokers, ClientID: cfg.Service},
		"audit", []string{audit.Topic}, consumer.Handler(st, log), log)
	if err != nil {
		return err
	}

	srv := httpx.New(cfg.Common, log)
	srv.AddCheck("immudb", st.Ping)
	srv.Engine.Use(principal.Middleware(verifier))
	(&api.Handler{Store: st, Authz: authzclient.New(cfg.AuthzURL)}).Register(srv.Engine)

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return srv.Run(ctx) })
	g.Go(func() error { return cons.Run(ctx) })
	return g.Wait()
}
