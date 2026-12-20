// Command discord runs the Discord bot integration: guild authorization, intranet role → Discord
// role synchronisation, public events → Discord scheduled events and account linking.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/pkg/logging"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/telemetry"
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

func main() {
	if err := run(); err != nil {
		slog.Error("discord stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logging.New(cfg.Service, cfg.LogLevel)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	return serve(ctx, cfg, log)
}

// services groups the wired components.
type services struct {
	api     discordapi.API
	guilds  *guilds.Service
	roles   *rolesync.Syncer
	events  *eventsync.Syncer
	links   *links.Service
	handler *api.Handler
	bot     *bot.Bot
}

func wire(cfg config.Config, st *store.Store, signer *principal.Signer, log *slog.Logger) services {
	var dapi discordapi.API = discordapi.Disabled{}
	if cfg.Enabled() {
		dapi = discordapi.NewDisgo(discordapi.Options{BotToken: cfg.BotToken, ApplicationID: cfg.ApplicationID,
			ClientSecret: cfg.ClientSecret, BaseURL: discordURL})
	} else {
		log.Warn("DISCORD_BOT_TOKEN not set: the Discord integration is disabled")
	}
	az := authzclient.New(cfg.AuthzURL)
	roles := &rolesync.Syncer{Store: st, API: dapi, Roles: &clients.Roles{Authz: az, Signer: signer}, Log: log}
	events := &eventsync.Syncer{Store: st, API: dapi, Log: log, PublicURL: cfg.PublicWebURL, Window: cfg.SyncWindow,
		Source: &clients.Events{BaseURL: cfg.EventsURL, HTTP: &http.Client{Timeout: 15 * time.Second}}}
	gs := &guilds.Service{Store: st, API: dapi, Roles: roles, Events: events, Log: log}
	ls := &links.Service{Store: st, API: dapi, Roles: roles, ClientID: cfg.ApplicationID, RedirectURL: cfg.RedirectURL}
	return services{api: dapi, guilds: gs, roles: roles, events: events, links: ls,
		handler: &api.Handler{Enabled: cfg.Enabled(), ApplicationID: cfg.ApplicationID, API: dapi, Guilds: gs,
			Info: &guilds.InfoCache{API: dapi, Roles: roles, TTL: infoCacheTTL}, Roles: roles, Events: events,
			Links: ls, Authz: az, Log: log},
		bot: &bot.Bot{Guilds: gs, Roles: roles, Events: events, Log: log},
	}
}

// serve wires the service and runs it until ctx is done.
func serve(ctx context.Context, cfg config.Config, log *slog.Logger) error {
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
	verifier, err := principal.NewVerifier(cfg.PrincipalKey)
	if err != nil {
		return err
	}
	signer, err := principal.NewSigner(cfg.SigningKey)
	if err != nil {
		return err
	}
	svc := wire(cfg, st, signer, log)

	kcfg := kafkax.Config{Brokers: cfg.KafkaBrokers, ClientID: cfg.Service}
	producer, err := kafkax.NewProducer(kcfg)
	if err != nil {
		return err
	}
	defer producer.Close()
	members, err := kafkax.NewConsumer(kcfg, consumer.MembersGroup, []string{consumer.MembersTopic},
		consumer.Members(svc.links, log), log)
	if err != nil {
		return err
	}

	srv := httpx.New(cfg.Common, log)
	srv.AddCheck("mongo", mongox.Ping(client))
	srv.AddCheck("kafka", producer.Ping)
	srv.Engine.Use(principal.Middleware(verifier))
	svc.handler.Register(srv.Engine)

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return srv.Run(ctx) })
	g.Go(func() error { return outbox.NewRelay(db, producer, log).Run(ctx) })
	g.Go(func() error { return members.Run(ctx) })
	if cfg.Enabled() {
		if err := runBot(ctx, g, cfg, db, kcfg, svc, log); err != nil {
			return err
		}
	}
	return g.Wait()
}
