// Command authz serves authorization decisions and step-up verification (ConnectRPC), roles, API
// keys, second factors, login history and organization settings (REST), backed by MongoDB and Permify.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/sync/errgroup"

	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/cryptox/barbican"
	"github.com/Atelier-Epita/intranet/pkg/gen/authz/v1/authzv1connect"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/pkg/logging"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/telemetry"
	"github.com/Atelier-Epita/intranet/services/authz/internal/api"
	"github.com/Atelier-Epita/intranet/services/authz/internal/apikeys"
	"github.com/Atelier-Epita/intranet/services/authz/internal/authorizer"
	"github.com/Atelier-Epita/intranet/services/authz/internal/config"
	"github.com/Atelier-Epita/intranet/services/authz/internal/consumer"
	"github.com/Atelier-Epita/intranet/services/authz/internal/keycloak"
	"github.com/Atelier-Epita/intranet/services/authz/internal/mfa"
	"github.com/Atelier-Epita/intranet/services/authz/internal/permify"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/rpc"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
	"github.com/Atelier-Epita/intranet/services/authz/internal/seed"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
	"github.com/Atelier-Epita/intranet/services/authz/internal/tuples"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	err := run(ctx)
	stop()
	if err != nil {
		slog.Error("authz stopped", "err", err)
		os.Exit(1)
	}
}

// openPermify connects to Permify, creates the tenant and writes the generated schema.
func openPermify(ctx context.Context, cfg config.Config) (*permify.Client, error) {
	pc, err := permify.Dial(permify.Config{Endpoint: cfg.PermifyAddr, Tenant: cfg.PermifyTenant, APIKey: cfg.PermifyAPIKey})
	if err != nil {
		return nil, err
	}
	for attempt := 0; ; attempt++ {
		if err = pc.EnsureTenant(ctx); err == nil || attempt == 10 {
			break
		}
		time.Sleep(time.Second)
	}
	if err == nil {
		err = pc.WriteSchema(ctx, schema.Generate())
	}
	if err != nil {
		_ = pc.Close()
		return nil, err
	}
	return pc, nil
}

// loadKEK returns the key encryption key of the TOTP secrets.
func loadKEK(ctx context.Context, s cryptox.KEKSettings) (cryptox.KEK, error) {
	if s.Source == "barbican" {
		return barbican.LoadKEK(ctx, barbican.Config{AuthURL: s.BarbicanAuthURL, CredentialID: s.BarbicanCredID,
			Secret: s.BarbicanSecret, Region: s.BarbicanRegion, SecretID: s.BarbicanSecretID})
	}
	return cryptox.NewAESKEKFromBase64(s.EnvKey)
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

	client, db, err := mongox.Connect(ctx, mongox.Config{URI: cfg.MongoURI, Database: cfg.MongoDatabase})
	if err != nil {
		return err
	}
	defer func() { _ = client.Disconnect(context.Background()) }()
	st := store.New(client, db)
	if err := st.EnsureIndexes(ctx); err != nil {
		return err
	}
	pc, err := openPermify(ctx, cfg)
	if err != nil {
		return err
	}
	defer func() { _ = pc.Close() }()

	syncer := tuples.New(pc, st, log)
	roleSvc := roles.New(st, syncer)
	keySvc := apikeys.New(st, syncer, roleSvc, cfg.APIKeyPepper)
	kek, err := loadKEK(ctx, cfg.KEK)
	if err != nil {
		return err
	}
	mfaSvc, err := mfa.New(st, cryptox.NewKeyring(db, kek), mfa.Config{
		RPID: cfg.WebAuthn.RPID, RPName: cfg.WebAuthn.RPName, Origins: cfg.WebAuthn.Origins,
	})
	if err != nil {
		return err
	}
	svcCtx := consumer.ServiceContext(ctx)
	if err := seed.Run(svcCtx, st, roleSvc, cfg.Env == "development"); err != nil {
		return err
	}
	if err := syncer.Reconcile(ctx); err != nil {
		return err
	}

	verifier, err := principal.NewVerifier(cfg.PrincipalKey)
	if err != nil {
		return err
	}
	authz := authorizer.New(st, pc, authorizer.Options{
		DefaultRole: cfg.DefaultRole, StepUpACR: cfg.StepUpACR, StepUpMaxAge: cfg.StepUpMaxAge,
	})

	kcfg := kafkax.Config{Brokers: cfg.KafkaBrokers, ClientID: cfg.Service}
	producer, err := kafkax.NewProducer(kcfg)
	if err != nil {
		return err
	}
	defer producer.Close()
	erasure := consumer.Erasure{Keys: keySvc, Roles: roleSvc, Logins: st, MFA: mfaSvc}
	cons, err := kafkax.NewConsumer(kcfg, cfg.Service, consumer.Topics, consumer.Handler(st, erasure, log), log)
	if err != nil {
		return err
	}

	srv := httpx.New(cfg.Common, log)
	srv.AddCheck("mongo", mongox.Ping(client))
	srv.AddCheck("permify", pc.Ping)
	srv.AddCheck("kafka", producer.Ping)
	srv.Engine.Use(principal.Middleware(verifier))
	(&api.Handler{
		Authz: authz, Roles: roleSvc, Keys: keySvc, Store: st, MFA: mfaSvc,
		StepUp: api.StepUp{ACR: cfg.StepUpACR, MaxAge: cfg.StepUpMaxAge},
	}).Register(srv.Engine)
	path, h := authzv1connect.NewAuthzServiceHandler(&rpc.Handler{Decider: authz, Keys: keySvc, Verifier: verifier, MFA: mfaSvc})
	srv.Engine.POST(path+"*method", gin.WrapH(h))

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return srv.Run(ctx) })
	g.Go(func() error { return cons.Run(ctx) })
	g.Go(func() error { return outbox.NewRelay(db, producer, log).Run(ctx) })
	g.Go(func() error { return syncer.Run(ctx, cfg.ReconcileEvery) })
	if k := cfg.Keycloak; k.Enabled() {
		ks := &keycloak.Sync{
			Source: keycloak.New(keycloak.Config{URL: k.URL, Realm: k.Realm, ClientID: k.ClientID, ClientSecret: k.ClientSecret, RoleClient: k.RoleClient}),
			Store:  st, Assigner: roleSvc, Log: log, Logins: k.Logins,
		}
		g.Go(func() error { return ks.Run(ctx, k.SyncEvery) })
	} else {
		log.Info("keycloak sync disabled (KEYCLOAK_URL not set)")
	}
	return g.Wait()
}
