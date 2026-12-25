// Command audit consumes audit records from Kafka, stores them in immudb and serves the audit API.
package main

import (
	"context"
	"log/slog"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/sync/errgroup"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/pkg/logging"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/service"
	"github.com/Atelier-Epita/intranet/pkg/telemetry"
	"github.com/Atelier-Epita/intranet/pkg/tlsx"
	"github.com/Atelier-Epita/intranet/services/audit/internal/api"
	"github.com/Atelier-Epita/intranet/services/audit/internal/config"
	"github.com/Atelier-Epita/intranet/services/audit/internal/consumer"
	"github.com/Atelier-Epita/intranet/services/audit/internal/store"
)

func main() { service.Main("audit", run) }

// openStore connects to immudb.
func openStore(ctx context.Context, cfg config.Config, db *mongo.Database, log *slog.Logger) (*store.Store, error) {
	tlsCfg, err := tlsx.Client(cfg.ImmudbTLS)
	if err != nil {
		return nil, err
	}
	key, err := store.ParsePublicKey(cfg.ImmudbPublicKey)
	if err != nil {
		return nil, err
	}
	if cfg.IsProduction() && key == nil {
		log.Warn("IMMUDB_SERVER_PUBLIC_KEY is not set: the state of immudb is not authenticated")
	}
	return store.Open(ctx, store.Options{
		Address: cfg.ImmudbAddress, Port: cfg.ImmudbPort, User: cfg.ImmudbUser, Password: cfg.ImmudbPassword,
		Database: cfg.ImmudbDatabase, TLS: tlsCfg, PublicKey: key, DB: db, IPRetention: cfg.IPRetention, Logger: log,
	})
}

// run wires the service from env vars and serves until ctx is cancelled.
func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logging.New(cfg.Service, cfg.LogLevel)

	if err := cfg.Validate(); err != nil {
		return err
	}
	if err := service.Prepare(cfg.Common, log); err != nil {
		return err
	}
	verifier, err := principal.NewVerifier(cfg.PrincipalKey, cfg.PrincipalServiceKeys...)
	if err != nil {
		return err
	}
	kcfg, err := kafkax.FromConfig(cfg.Kafka, cfg.Service)
	if err != nil {
		return err
	}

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
	st, err := openStore(ctx, cfg, db, log)
	if err != nil {
		return err
	}
	defer func() { _ = st.Close(context.Background()) }()

	cons, err := kafkax.NewConsumer(kcfg, "audit", []string{audit.Topic}, consumer.Handler(st, log), log)
	if err != nil {
		return err
	}

	srv := httpx.New(cfg.Common, log)
	srv.AddCheck("immudb", st.Ping)
	srv.AddCheck("mongo", mongox.Ping(client))
	srv.Engine.Use(principal.Middleware(verifier))
	(&api.Handler{Store: st, Authz: authzclient.New(cfg.AuthzURL)}).Register(srv.Engine)

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return srv.Run(ctx) })
	g.Go(func() error { return cons.Run(ctx) })
	return g.Wait()
}
