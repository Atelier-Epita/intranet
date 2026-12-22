// Command events serves the calendar: events, recurrences, public and per-user ICS feeds,
// pushes public events to Google Calendar and applies member erasures.
package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/service"
	"github.com/Atelier-Epita/intranet/services/events/internal/api"
	"github.com/Atelier-Epita/intranet/services/events/internal/config"
	"github.com/Atelier-Epita/intranet/services/events/internal/erasure"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
	"github.com/Atelier-Epita/intranet/services/events/internal/gcal"
	"github.com/Atelier-Epita/intranet/services/events/internal/store"
	"github.com/Atelier-Epita/intranet/services/events/internal/token"
)

func main() { service.Main("events", run) }

func calendar(ctx context.Context, cfg config.Google, log *slog.Logger) (gcal.Calendar, error) {
	if !cfg.Enabled() {
		log.Warn("google calendar not configured: using fake calendar")
		return gcal.NewFake(log), nil
	}
	return gcal.NewGoogle(ctx, cfg.SAJSONFile, cfg.CalendarID)
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	signer, err := principal.NewSigner(cfg.SigningKey)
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
	cal, err := calendar(ctx, cfg.Google, app.Log)
	if err != nil {
		return err
	}

	tz, _ := time.LoadLocation(cfg.DefaultTimezone) // validated by config.Load
	events := &event.Service{Store: st, DefaultTZ: cfg.DefaultTimezone, PurgeDelay: cfg.PurgeDelay}
	syncer := &gcal.Syncer{Store: st, Calendar: cal}
	tokens := &token.Service{Store: st, PublicURL: cfg.PublicURL}
	(&api.Handler{
		Events: events, Tokens: tokens, Sync: syncer,
		Authz: authzclient.New(cfg.AuthzURL), Signer: signer,
		Feed: api.Feed{Name: cfg.CalendarName, Host: cfg.Host, TZ: tz},
	}).Register(app.Server.Engine)

	app.Consume("events-gcal", []string{event.Topic}, syncer.Handle)
	app.Consume(erasure.Group, []string{erasure.Topic}, erasure.Handler(tokens, events, app.Log))
	app.Every("events-purge", cfg.PurgeInterval, "events purged", events.PurgeDue)
	app.Every("events-gcal-reconcile", cfg.Google.ReconcileInterval, "google calendar reconciled", syncer.SyncAll)
	return app.Run(ctx)
}
