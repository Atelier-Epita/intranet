// Command bank-sync synchronises bank accounts and transactions (read-only) from the configured
// providers, tracks consent expiry and publishes imported transactions for finance.
package main

import (
	"context"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/cryptox/barbican"
	"github.com/Atelier-Epita/intranet/pkg/service"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/api"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/bank"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/config"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/store"
)

func main() { service.Main("bank-sync", run) }

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	kek, err := barbican.Load(ctx, cfg.KEK)
	if err != nil {
		return err
	}
	providers, err := cfg.Registry()
	if err != nil {
		return err
	}
	app, err := service.Start(ctx, cfg.Backend)
	if err != nil {
		return err
	}
	defer app.Close()
	st := store.New(app.Mongo, app.DB)
	if err := st.EnsureIndexes(ctx); err != nil {
		return err
	}

	app.Log.Info("bank providers enabled", "providers", providers.Names())
	keys := cryptox.NewKeyring(app.DB, kek)
	svc := &bank.Service{Store: st, Keys: keys, KEK: kek, Providers: providers, Settings: cfg.Bank, Log: app.Log}
	if n, err := svc.SealStored(ctx); err != nil {
		return err
	} else if n > 0 {
		app.Log.InfoContext(ctx, "transaction texts sealed", "count", n)
	}
	(&api.Handler{Bank: svc, Authz: authzclient.New(cfg.AuthzURL)}).Register(app.Server.Engine)

	app.Every("bank-sync-consents", cfg.ConsentInterval, "bank consent events published", svc.CheckConsents)
	app.Every("bank-sync-rewrap", cryptox.RewrapInterval, "data keys rewrapped", keys.Rewrap)
	app.Every("bank-sync-run", cfg.SyncInterval, "bank transactions imported", svc.SyncDue)
	return app.Run(ctx)
}
