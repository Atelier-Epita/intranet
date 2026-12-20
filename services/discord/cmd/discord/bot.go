package main

import (
	"context"
	"log/slog"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/sync/errgroup"

	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/pkg/lease"
	"github.com/Atelier-Epita/intranet/services/discord/internal/bot"
	"github.com/Atelier-Epita/intranet/services/discord/internal/config"
	"github.com/Atelier-Epita/intranet/services/discord/internal/consumer"
	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/eventsync"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
)

// runBot starts what needs a bot token: Kafka-driven syncs, the gateway and the reconcile job.
func runBot(ctx context.Context, g *errgroup.Group, cfg config.Config, db *mongo.Database, kcfg kafkax.Config, svc services, log *slog.Logger) error {
	deb := &eventsync.Debouncer{Sync: svc.events.SyncEvent, Delay: debounce, Log: log}
	evc, err := kafkax.NewConsumer(kcfg, consumer.EventsGroup, []string{consumer.EventsTopic}, consumer.Events(deb, log), log)
	if err != nil {
		return err
	}
	azc, err := kafkax.NewConsumer(kcfg, consumer.AuthzGroup, consumer.AuthzTopics, consumer.Authz(svc.roles, log, roleChangeLag), log)
	if err != nil {
		return err
	}
	svcCtx := store.ServiceContext(ctx)
	g.Go(func() error { return evc.Run(ctx) })
	g.Go(func() error { return azc.Run(ctx) })
	g.Go(func() error {
		gw := &discordapi.DisgoGateway{Token: cfg.BotToken, Log: log, URL: gatewayURL}
		bot.RunLeased(svcCtx, lease.New(db, "discord-gateway", 2*gatewayLease), gatewayLease, log,
			func(ctx context.Context) error { return gw.Run(ctx, svc.bot) })
		return nil
	})
	g.Go(func() error {
		every := cfg.ReconcileInterval
		lease.RunEvery(svcCtx, lease.New(db, "discord-reconcile", 2*every), every, log, svc.bot.Reconcile)
		return nil
	})
	return nil
}
