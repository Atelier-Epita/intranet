// Command authz serves authorization decisions and step-up verification (ConnectRPC), roles, API
// keys, second factors, login history and organization settings (REST), backed by MongoDB and Permify.
package main

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/cryptox/barbican"
	"github.com/Atelier-Epita/intranet/pkg/gen/authz/v1/authzv1connect"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/service"
	"github.com/Atelier-Epita/intranet/pkg/tlsx"
	"github.com/Atelier-Epita/intranet/services/authz/internal/api"
	"github.com/Atelier-Epita/intranet/services/authz/internal/apikeys"
	"github.com/Atelier-Epita/intranet/services/authz/internal/authorizer"
	"github.com/Atelier-Epita/intranet/services/authz/internal/config"
	"github.com/Atelier-Epita/intranet/services/authz/internal/consumer"
	"github.com/Atelier-Epita/intranet/services/authz/internal/keycloak"
	"github.com/Atelier-Epita/intranet/services/authz/internal/mfa"
	"github.com/Atelier-Epita/intranet/services/authz/internal/migrate"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/permify"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/rpc"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
	"github.com/Atelier-Epita/intranet/services/authz/internal/seed"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
	"github.com/Atelier-Epita/intranet/services/authz/internal/tuples"
)

func main() { service.Main("authz", run) }

// openPermify connects to Permify, creates the tenant and writes the generated schema.
func openPermify(ctx context.Context, cfg config.Config) (*permify.Client, error) {
	tlsCfg, err := tlsx.Client(cfg.PermifyTLS)
	if err != nil {
		return nil, err
	}
	pc, err := permify.Dial(permify.Config{Endpoint: cfg.PermifyAddr, Tenant: cfg.PermifyTenant, APIKey: cfg.PermifyAPIKey, TLS: tlsCfg})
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

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	kek, err := barbican.Load(ctx, cfg.KEK)
	if err != nil {
		return err
	}
	app, err := service.Start(ctx, cfg.Backend)
	if err != nil {
		return err
	}
	defer app.Close()
	log := app.Log
	st := store.New(app.Mongo, app.DB)
	st.Log = app.Log
	if err := st.EnsureIndexes(ctx); err != nil {
		return err
	}
	if cfg.IsProduction() && (!cfg.PermifyTLS.Enabled || cfg.PermifyAPIKey == "") {
		log.Warn("Permify is reached without TLS or API key: whoever reaches it can grant permissions")
	}
	pc, err := openPermify(ctx, cfg)
	if err != nil {
		return err
	}
	defer func() { _ = pc.Close() }()

	syncer := tuples.New(pc, st, log)
	roleSvc := roles.New(st, syncer)
	keySvc := apikeys.New(st, syncer, roleSvc, cfg.APIKeyPepper)
	keys := cryptox.NewKeyring(app.DB, kek)
	mfaSvc, err := mfa.New(st, keys, mfa.Config{
		RPID: cfg.WebAuthn.RPID, RPName: cfg.WebAuthn.RPName, Origins: cfg.WebAuthn.Origins,
	})
	if err != nil {
		return err
	}
	// Before the reconciliation, which writes the tuples of the renamed grants and deletes the old ones.
	if n, err := migrate.Run(principal.ServiceContext(ctx, model.Service), roleSvc, keySvc); err != nil {
		return err
	} else if n > 0 {
		log.Info("grants on production items moved to projects", "roles_and_keys", n)
	}
	if err := seed.Run(principal.ServiceContext(ctx, model.Service), st, roleSvc, cfg.Env == "development"); err != nil {
		return err
	}
	if err := syncer.Reconcile(ctx); err != nil {
		return err
	}
	authz := authorizer.New(st, pc, authorizer.Options{
		DefaultRole: cfg.DefaultRole, StepUpACR: cfg.StepUpACR, StepUpMaxAge: cfg.StepUpMaxAge,
	})

	app.Server.AddCheck("permify", pc.Ping)
	(&api.Handler{
		Authz: authz, Roles: roleSvc, Keys: keySvc, Store: st, MFA: mfaSvc,
		StepUp: api.StepUp{ACR: cfg.StepUpACR, MaxAge: cfg.StepUpMaxAge},
	}).Register(app.Server.Engine)
	path, h := authzv1connect.NewAuthzServiceHandler(&rpc.Handler{Decider: authz, Keys: keySvc, Verifier: app.Verifier, MFA: mfaSvc})
	app.Server.Engine.POST(path+"*method", gin.WrapH(h))

	members := consumer.Lifecycle{Keys: keySvc, Roles: roleSvc, Store: st, MFA: mfaSvc}
	app.Consume(cfg.Service, consumer.Topics, consumer.Handler(st, members, log))
	app.Every("authz-rewrap", cryptox.RewrapInterval, "data keys rewrapped", keys.Rewrap)
	app.Every("authz-login-retention", time.Hour, "old logins deleted", func(ctx context.Context) (int, error) {
		return st.PurgeLogins(ctx, time.Now().Add(-cfg.LoginRetention))
	})
	app.Go(func(ctx context.Context) error { return syncer.Run(ctx, cfg.ReconcileEvery) })
	if k := cfg.Keycloak; k.Enabled() {
		ks := &keycloak.Sync{
			Source: keycloak.New(keycloak.Config{URL: k.URL, Realm: k.Realm, ClientID: k.ClientID, ClientSecret: k.ClientSecret, RoleClient: k.RoleClient}),
			Store:  st, Roles: roleSvc, Log: log, Logins: k.Logins,
		}
		app.Go(func(ctx context.Context) error { return ks.Run(ctx, k.SyncEvery) })
	} else {
		log.Info("keycloak sync disabled (KEYCLOAK_URL not set)")
	}
	return app.Run(ctx)
}
