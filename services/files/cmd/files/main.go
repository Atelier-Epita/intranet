// Command files serves file uploads (conversion, sanitisation), metadata and presigned download URLs.
package main

import (
	"context"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/service"
	"github.com/Atelier-Epita/intranet/services/files/internal/api"
	"github.com/Atelier-Epita/intranet/services/files/internal/config"
	"github.com/Atelier-Epita/intranet/services/files/internal/consumer"
	"github.com/Atelier-Epita/intranet/services/files/internal/delegate"
	"github.com/Atelier-Epita/intranet/services/files/internal/file"
	"github.com/Atelier-Epita/intranet/services/files/internal/media"
	"github.com/Atelier-Epita/intranet/services/files/internal/storage"
	"github.com/Atelier-Epita/intranet/services/files/internal/store"
)

func main() { service.Main("files", run) }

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
	blobs := storage.New(cfg.S3, cfg.Bucket)
	app.Server.AddCheck("s3", blobs.Ping)
	files := &file.Service{
		Store: st, Blobs: blobs, Authz: authzclient.New(cfg.AuthzURL), MaxBytes: cfg.MaxBytes,
		Delegate: delegate.New(cfg.Delegates, cfg.DelegateTimeout),
		Limits:   media.Limits{MaxDimension: cfg.MaxImageDimension, ThumbDimension: cfg.ThumbDimension, MaxPixels: cfg.MaxPixels},
		URLTTL:   cfg.URLTTL, PurgeDelay: cfg.PurgeDelay, Workers: make(chan struct{}, cfg.ConvertWorkers), Log: app.Log,
	}
	(&api.Handler{Files: files, MaxBytes: cfg.MaxBytes}).Register(app.Server.Engine)

	app.Consume("files", consumer.Topics, consumer.Handler(files, app.Log))
	app.Every("files-purge", cfg.PurgeInterval, "files purged", files.PurgeDue)
	return app.Run(ctx)
}
