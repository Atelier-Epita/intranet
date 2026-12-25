// Package service bootstraps the backend services: logs, telemetry, MongoDB, Kafka, the HTTP server
// and the background work, all stopped together.
package service

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/sync/errgroup"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/pkg/lease"
	"github.com/Atelier-Epita/intranet/pkg/logging"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/telemetry"
	"github.com/Atelier-Epita/intranet/pkg/tlsx"
)

// Main calls run with a context cancelled by SIGINT and SIGTERM and exits with status 1 on error.
func Main(name string, run func(ctx context.Context) error) {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	err := run(ctx)
	stop()
	if err != nil {
		slog.Error(name+" stopped", "err", err)
		os.Exit(1)
	}
}

// Prepare applies the settings shared by every service that must precede its connections.
func Prepare(cfg config.Common, log *slog.Logger) error {
	if cfg.IsProduction() && cfg.AllowInsecureInternal {
		log.Warn("ALLOW_INSECURE_INTERNAL is set: internal connections may be clear or unauthenticated")
	}
	return tlsx.TrustCA(cfg.InternalCAFile)
}

// App holds the connections and background work of a service.
type App struct {
	Log   *slog.Logger
	Mongo *mongo.Client
	DB    *mongo.Database
	// Server checks MongoDB and Kafka for readiness and verifies principal tokens.
	Server *httpx.Server
	// Verifier verifies principal tokens.
	Verifier *principal.Verifier

	name    string
	kafka   kafkax.Config
	tasks   []func(ctx context.Context) error
	closers []func()
}

// Start connects the service. Close must be called when it succeeds.
func Start(ctx context.Context, cfg config.Backend) (_ *App, err error) {
	a := &App{
		Log: logging.New(cfg.Service, cfg.LogLevel), name: cfg.Service,
	}
	defer func() {
		if err != nil {
			a.Close()
		}
	}()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if err := Prepare(cfg.Common, a.Log); err != nil {
		return nil, err
	}
	if a.Verifier, err = verifier(cfg); err != nil {
		return nil, err
	}
	if a.kafka, err = kafkax.FromConfig(cfg.Kafka, cfg.Service); err != nil {
		return nil, err
	}
	shutdown, err := telemetry.Setup(ctx, cfg.Common)
	if err != nil {
		return nil, err
	}
	a.closers = append(a.closers, func() { _ = shutdown(context.Background()) })
	if a.Mongo, a.DB, err = mongox.Connect(ctx, mongox.Config{URI: cfg.MongoURI, Database: cfg.MongoDatabase}); err != nil {
		return nil, err
	}
	a.closers = append(a.closers, func() { _ = a.Mongo.Disconnect(context.Background()) })
	producer, err := kafkax.NewProducer(a.kafka)
	if err != nil {
		return nil, err
	}
	a.closers = append(a.closers, producer.Close)

	a.Server = httpx.New(cfg.Common, a.Log)
	a.Server.AddCheck("mongo", mongox.Ping(a.Mongo))
	a.Server.AddCheck("kafka", producer.Ping)
	a.Server.Engine.Use(principal.Middleware(a.Verifier))
	a.Go(a.Server.Run)
	a.Go(outbox.NewRelay(a.DB, producer, a.Log).Run)
	return a, nil
}

// verifier returns the verifier of cfg, after checking that others accept what the service signs.
func verifier(cfg config.Backend) (*principal.Verifier, error) {
	v, err := principal.NewVerifier(cfg.PrincipalKey, cfg.PrincipalServiceKeys...)
	if err != nil || cfg.PrincipalSigningKey == "" {
		return v, err
	}
	s, err := principal.NewSigner(cfg.PrincipalSigningKey)
	if err != nil {
		return nil, err
	}
	return v, v.CheckSigner(cfg.Service, s)
}

// Close releases the connections.
func (a *App) Close() {
	for i := len(a.closers) - 1; i >= 0; i-- {
		a.closers[i]()
	}
}

// Go adds a task started by Run; its error stops the service.
func (a *App) Go(task func(ctx context.Context) error) { a.tasks = append(a.tasks, task) }

// Consume handles the domain events of topics in a consumer group (see kafkax.Events).
func (a *App) Consume(group string, topics []string, fn kafkax.EventFunc) {
	a.Go(func(ctx context.Context) error {
		c, err := kafkax.NewConsumer(a.kafka, group, topics, kafkax.Events(a.name, a.Log, fn), a.Log)
		if err != nil {
			return err
		}
		return c.Run(ctx)
	})
}

// Every runs job as the service principal at every interval on one replica (see lease.Every).
func (a *App) Every(name string, interval time.Duration, what string, job func(ctx context.Context) (int, error)) {
	a.Go(func(ctx context.Context) error {
		lease.Every(principal.ServiceContext(ctx, a.name), a.DB, name, interval, a.Log, what, job)
		return nil
	})
}

// Run starts the server, the outbox relay and the added tasks, until ctx is cancelled or one fails.
func (a *App) Run(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)
	for _, task := range a.tasks {
		g.Go(func() error { return task(ctx) })
	}
	return g.Wait()
}
