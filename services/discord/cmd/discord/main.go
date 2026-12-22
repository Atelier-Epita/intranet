// Command discord runs the Discord bot integration: guild authorization, intranet role → Discord
// role synchronisation, public events → Discord scheduled events and account linking.
package main

import (
	"context"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/lease"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/service"
	"github.com/Atelier-Epita/intranet/services/discord/internal/api"
	"github.com/Atelier-Epita/intranet/services/discord/internal/bot"
	"github.com/Atelier-Epita/intranet/services/discord/internal/clients"
	"github.com/Atelier-Epita/intranet/services/discord/internal/config"
	"github.com/Atelier-Epita/intranet/services/discord/internal/consumer"
	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/eventsync"
	"github.com/Atelier-Epita/intranet/services/discord/internal/guilds"
	"github.com/Atelier-Epita/intranet/services/discord/internal/links"
	"github.com/Atelier-Epita/intranet/services/discord/internal/rolesync"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
)

// Timings.
const (
	debounce      = 5 * time.Second
	gatewayLease  = 30 * time.Second
	infoCacheTTL  = time.Minute
	roleChangeLag = 10 * time.Second
)

// Discord endpoints, overridden by tests (empty: the real ones).
var (
	discordURL string
	gatewayURL string
)

func main() { service.Main("discord", run) }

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

	var dapi discordapi.API = discordapi.Disabled{}
	if cfg.Enabled() {
		dapi = discordapi.NewDisgo(discordapi.Options{BotToken: cfg.BotToken, ApplicationID: cfg.ApplicationID,
			ClientSecret: cfg.ClientSecret, BaseURL: discordURL})
	} else {
		app.Log.Warn("DISCORD_BOT_TOKEN not set: the Discord integration is disabled")
	}
	az := authzclient.New(cfg.AuthzURL)
	roles := &rolesync.Syncer{Store: st, API: dapi, Roles: &clients.Roles{Authz: az, Signer: signer}}
	events := &eventsync.Syncer{Store: st, API: dapi, Source: clients.NewEvents(cfg.EventsURL),
		PublicURL: cfg.PublicWebURL, Window: cfg.SyncWindow}
	gs := &guilds.Service{Store: st, API: dapi, Roles: roles, Events: events}
	ls := &links.Service{Store: st, API: dapi, Roles: roles, ClientID: cfg.ApplicationID, RedirectURL: cfg.RedirectURL}
	handler := &api.Handler{Enabled: cfg.Enabled(), ApplicationID: cfg.ApplicationID, API: dapi, Guilds: gs,
		Info: &guilds.InfoCache{API: dapi, Roles: roles, TTL: infoCacheTTL}, Roles: roles, Events: events,
		Links: ls, Authz: az, Log: app.Log}
	handler.Register(app.Server.Engine)

	app.Consume(consumer.MembersGroup, []string{consumer.MembersTopic}, consumer.Members(ls.Unlink, app.Log))
	if cfg.Enabled() {
		b := &bot.Bot{Guilds: gs, Roles: roles, Events: events, Log: app.Log}
		gateway := &discordapi.DisgoGateway{Token: cfg.BotToken, Log: app.Log, URL: gatewayURL}
		deb := &eventsync.Debouncer{Sync: events.SyncEvent, Delay: debounce, Log: app.Log}
		app.Consume(consumer.EventsGroup, []string{consumer.EventsTopic}, consumer.Events(deb.Schedule))
		app.Consume(consumer.AuthzGroup, consumer.AuthzTopics, consumer.Authz(roles, app.Log, roleChangeLag))
		app.Go(func(ctx context.Context) error {
			bot.RunLeased(ctx, lease.New(app.DB, "discord-gateway", 2*gatewayLease), gatewayLease, app.Log,
				func(ctx context.Context) error { return gateway.Run(ctx, b) })
			return nil
		})
		app.Every("discord-reconcile", cfg.ReconcileInterval, "discord reconciled",
			func(ctx context.Context) (int, error) { return 0, b.Reconcile(ctx) })
	}
	return app.Run(ctx)
}
