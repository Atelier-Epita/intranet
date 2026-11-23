// Command gateway is the public entry point: sessions, API keys, edge protection and routing.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/sync/errgroup"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/pkg/logging"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/telemetry"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/api"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/apikey"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/config"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/events"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/kv"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/oidcauth"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/proxy"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/pubcache"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/ratelimit"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/session"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	err := run(ctx)
	stop()
	if err != nil {
		slog.Error("gateway stopped", "err", err)
		os.Exit(1)
	}
}

// run wires the gateway from env vars and serves until ctx is cancelled.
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

	signer, err := principal.NewSigner(cfg.SigningKey)
	if err != nil {
		return err
	}
	store := kv.Connect(ctx, kv.Options{Addr: cfg.ValkeyAddr, Password: cfg.ValkeyPassword}, log)
	defer store.Close()

	kcfg := kafkax.Config{Brokers: cfg.KafkaBrokers, ClientID: cfg.Service}
	producer, err := kafkax.NewProducer(kcfg)
	if err != nil {
		return err
	}
	defer producer.Close()
	pub := events.NewAsync(producer, cfg.EventBuffer, log)

	authz := authzclient.New(cfg.AuthzURL).RPC()
	keys := apikey.New(authz, store, cfg.APIKeyCacheTTL, log)
	cons, err := kafkax.NewConsumer(kcfg, "gateway", []string{apikey.Topic}, keys.HandleEvent, log)
	if err != nil {
		return err
	}

	gw := &api.Gateway{
		Cfg: cfg, Sessions: session.NewStore(store, cfg.SessionIdle, cfg.SessionAbsolute), Signer: signer,
		Authz: authz, APIKeys: keys, Limiter: ratelimit.New(store, cfg.RateLimits, log),
		Cache: pubcache.New(store, cfg.PublicCacheTTL, cfg.PublicCacheBytes, log),
		Proxy: proxy.New(cfg.Routes, cfg.UpstreamTimeout, log), Events: pub, Log: log,
	}
	if cfg.OIDC.Enabled() {
		gw.OIDC = oidcauth.New(cfg.OIDC, nil)
	}
	if cfg.DevLoginEnabled() {
		log.Warn("dev login enabled: never use in production")
	}

	srv := httpx.New(cfg.Common, log)
	if err := srv.TrustProxies(cfg.TrustedProxies); err != nil {
		return err
	}
	gw.Register(srv.Engine)

	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error { return srv.Run(gctx) })
	g.Go(func() error { return cons.Run(gctx) })
	g.Go(func() error { return pub.Run(gctx) })
	return g.Wait()
}
