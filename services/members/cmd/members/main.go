// Command members serves member profiles, provisioning, membership terms, trainings and history.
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
	"github.com/Atelier-Epita/intranet/services/members/internal/api"
	"github.com/Atelier-Epita/intranet/services/members/internal/config"
	"github.com/Atelier-Epita/intranet/services/members/internal/history"
	"github.com/Atelier-Epita/intranet/services/members/internal/login"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
	"github.com/Atelier-Epita/intranet/services/members/internal/membership"
	"github.com/Atelier-Epita/intranet/services/members/internal/provision"
	"github.com/Atelier-Epita/intranet/services/members/internal/store"
	"github.com/Atelier-Epita/intranet/services/members/internal/training"
)

func main() {
	if err := run(); err != nil {
		slog.Error("members stopped", "err", err)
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

func providers(ctx context.Context, cfg config.Config, log *slog.Logger) (provision.Workspace, provision.Directory, error) {
	var ws provision.Workspace = provision.FakeWorkspace{Log: log}
	var dir provision.Directory = provision.FakeDirectory{Log: log, Domain: cfg.Google.Domain}
	if cfg.Google.Enabled() {
		g, err := provision.NewGoogle(ctx, cfg.Google.SAJSONFile, cfg.Google.AdminSubject)
		if err != nil {
			return nil, nil, err
		}
		ws = g
	} else {
		log.Warn("google workspace not configured: using fake provisioning")
	}
	if cfg.Keycloak.Enabled() {
		k := cfg.Keycloak
		dir = provision.NewKeycloak(k.URL, k.Realm, k.ClientID, k.ClientSecret, k.GoogleIDP)
	} else {
		log.Warn("keycloak not configured: using fake provisioning")
	}
	return ws, dir, nil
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
	ws, dir, err := providers(ctx, cfg, log)
	if err != nil {
		return err
	}
	ms := &membership.Service{Store: st, StartMonth: time.Month(cfg.TermStartMonth), Log: log}
	if err := ms.Seed(ctx); err != nil {
		return err
	}
	mem := &member.Service{
		Store: st, Keys: cryptox.NewKeyring(db, kek), Workspace: ws, Directory: dir, Membership: ms,
		Domain: cfg.Google.Domain, PurgeDelay: cfg.PurgeDelay, DefaultStatus: cfg.DefaultStatus, Log: log,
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
	cons, err := kafkax.NewConsumer(kcfg, "members", []string{history.AssignmentTopic}, history.Handler(st.RoleHistory, log), log)
	if err != nil {
		return err
	}
	logins, err := kafkax.NewConsumer(kcfg, login.Group, []string{login.SessionTopic}, login.Handler(mem, log), log)
	if err != nil {
		return err
	}

	srv := httpx.New(cfg.Common, log)
	srv.AddCheck("mongo", mongox.Ping(client))
	srv.AddCheck("kafka", producer.Ping)
	srv.Engine.Use(principal.Middleware(verifier))
	(&api.Handler{
		Members: mem, Membership: ms, Trainings: &training.Service{Store: st},
		History: &history.Service{Sources: history.Sources(st)}, Authz: authzclient.New(cfg.AuthzURL),
	}).Register(srv.Engine)

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return srv.Run(ctx) })
	g.Go(func() error { return outbox.NewRelay(db, producer, log).Run(ctx) })
	g.Go(func() error { return cons.Run(ctx) })
	g.Go(func() error { return logins.Run(ctx) })
	g.Go(func() error {
		lease.RunEvery(ctx, lease.New(db, "members-purge", 2*cfg.PurgeInterval), cfg.PurgeInterval, log, func(ctx context.Context) error {
			n, err := mem.PurgeDue(ctx)
			if n > 0 {
				log.InfoContext(ctx, "members purged", "count", n)
			}
			return err
		})
		return nil
	})
	g.Go(func() error {
		lease.RunEvery(ctx, lease.New(db, "members-renewal", 2*cfg.RenewalInterval), cfg.RenewalInterval, log, func(ctx context.Context) error {
			n, err := ms.Renew(ctx)
			if n > 0 {
				log.InfoContext(ctx, "membership terms renewed", "count", n)
			}
			return err
		})
		return nil
	})
	return g.Wait()
}
