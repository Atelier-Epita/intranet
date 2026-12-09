// Command mcp is the Model Context Protocol server: Claude, ChatGPT and other MCP clients use the
// intranet through it, with the caller's own OAuth token or API key forwarded to the gateway.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/logging"
	"github.com/Atelier-Epita/intranet/pkg/telemetry"
	"github.com/Atelier-Epita/intranet/services/mcp/internal/api"
	"github.com/Atelier-Epita/intranet/services/mcp/internal/auth"
	"github.com/Atelier-Epita/intranet/services/mcp/internal/config"
	"github.com/Atelier-Epita/intranet/services/mcp/internal/gateway"
	"github.com/Atelier-Epita/intranet/services/mcp/internal/openapi"
	"github.com/Atelier-Epita/intranet/services/mcp/internal/tools"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	err := run(ctx)
	stop()
	if err != nil {
		slog.Error("mcp stopped", "err", err)
		os.Exit(1)
	}
}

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

	srv, err := newServer(cfg, log)
	if err != nil {
		return err
	}
	if cfg.DevTokens {
		log.Warn("dev session tokens accepted: never use in production")
	}
	return srv.Run(ctx)
}

// newServer wires the HTTP server from the configuration.
func newServer(cfg config.Config, log *slog.Logger) (*httpx.Server, error) {
	cat, err := openapi.Load()
	if err != nil {
		return nil, err
	}
	gw := gateway.New(cfg.GatewayURL, cfg.UpstreamTimeout)
	s := mcp.NewServer(&mcp.Implementation{Name: "atelier-intranet", Title: "Atelier intranet", Version: "1.0.0"},
		&mcp.ServerOptions{Instructions: tools.Instructions, Logger: log})
	tools.Register(s, tools.Deps{Gateway: gw, Catalog: cat, WebURL: cfg.WebURL, MaxBytes: cfg.MaxResultBytes,
		DefaultLimit: cfg.DefaultLimit})
	v := auth.New(auth.Options{IssuerURL: cfg.IssuerURL, Audience: cfg.Audience, Gateway: gw, CacheTTL: cfg.TokenCacheTTL,
		DevTokens: cfg.DevTokens})

	srv := httpx.New(cfg.Common, log)
	if err := srv.TrustProxies(cfg.TrustedProxies); err != nil {
		return nil, err
	}
	srv.AddCheck("gateway", gatewayCheck(cfg.GatewayURL))
	(&api.Handler{Cfg: cfg, Server: s, Verify: v.Verify}).Register(srv.Engine)
	log.Info("mcp catalog loaded", "operations", cat.Len())
	return srv, nil
}

// gatewayCheck reports the gateway liveness.
func gatewayCheck(base string) httpx.Check {
	hc := &http.Client{}
	return func(ctx context.Context) error {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/healthz", nil)
		if err != nil {
			return err
		}
		res, err := hc.Do(req)
		if err != nil {
			return err
		}
		_ = res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return fmt.Errorf("gateway: status %d", res.StatusCode)
		}
		return nil
	}
}
