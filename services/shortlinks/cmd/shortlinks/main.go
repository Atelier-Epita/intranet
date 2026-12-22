// Command shortlinks serves short share links (<web>/s/<id>) that point to intranet pages.
package main

import (
	"context"

	"github.com/Atelier-Epita/intranet/pkg/service"
	"github.com/Atelier-Epita/intranet/services/shortlinks/internal/api"
	"github.com/Atelier-Epita/intranet/services/shortlinks/internal/config"
	"github.com/Atelier-Epita/intranet/services/shortlinks/internal/link"
	"github.com/Atelier-Epita/intranet/services/shortlinks/internal/store"
)

func main() { service.Main("shortlinks", run) }

func run(ctx context.Context) error {
	cfg, err := config.Load()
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
	links := &link.Service{Store: st, PublicWebURL: cfg.PublicWebURL, TTL: cfg.TTL, MinLength: cfg.MinLength}
	(&api.Handler{Links: links}).Register(app.Server.Engine)
	return app.Run(ctx)
}
