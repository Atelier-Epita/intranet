// Package httpx bootstraps Gin HTTP servers with the project middlewares.
package httpx

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/Atelier-Epita/intranet/pkg/config"
)

// Check is a readiness probe for a dependency.
type Check func(ctx context.Context) error

// Server wraps a Gin engine with health endpoints and graceful shutdown.
type Server struct {
	Engine *gin.Engine
	cfg    config.Common
	log    *slog.Logger
	mu     sync.RWMutex
	checks map[string]Check
}

// New returns a server with recovery, request ID, tracing, access log and problem middlewares.
func New(cfg config.Common, log *slog.Logger) *Server {
	if cfg.Env != config.EnvDevelopment {
		gin.SetMode(gin.ReleaseMode)
	}
	e := gin.New()
	e.ContextWithFallback = true
	_ = e.SetTrustedProxies(nil)
	e.RemoteIPHeaders = []string{"X-Forwarded-For"} // the only one every trusted proxy sets
	s := &Server{Engine: e, cfg: cfg, log: log, checks: map[string]Check{}}
	e.Use(gin.CustomRecovery(s.recover), RequestID(), otelgin.Middleware(cfg.Service), hidePath, s.accessLog, Problems(log))
	e.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	e.GET("/readyz", s.ready)
	return s
}

// SafePath returns path as it may be logged: what follows the area of a public path can be a secret, such
// as the token of a personal calendar.
func SafePath(path string) string {
	rest, ok := strings.CutPrefix(path, publicPrefix)
	if !ok {
		return path
	}
	if area, _, deeper := strings.Cut(rest, "/"); deeper {
		return publicPrefix + area + "/*"
	}
	return path
}

const publicPrefix = "/v1/public/"

// hidePath replaces the path otelgin put on the request span.
func hidePath(c *gin.Context) {
	if p := c.Request.URL.Path; SafePath(p) != p {
		trace.SpanFromContext(c.Request.Context()).SetAttributes(attribute.String("url.path", SafePath(p)))
	}
}

// TrustProxies sets the CIDRs allowed to provide X-Forwarded-For.
func (s *Server) TrustProxies(cidrs []string) error { return s.Engine.SetTrustedProxies(cidrs) }

// AddCheck registers a readiness check.
func (s *Server) AddCheck(name string, fn Check) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.checks[name] = fn
}

func (s *Server) ready(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	s.mu.RLock()
	defer s.mu.RUnlock()
	status, out := http.StatusOK, gin.H{}
	for name, fn := range s.checks {
		if err := fn(ctx); err != nil {
			s.log.WarnContext(ctx, "readiness check failed", "check", name, "err", err)
			status, out[name] = http.StatusServiceUnavailable, "down"
			continue
		}
		out[name] = "up"
	}
	c.JSON(status, out)
}

func (s *Server) recover(c *gin.Context, err any) {
	s.log.ErrorContext(c.Request.Context(), "panic recovered", "panic", err)
	c.AbortWithStatus(http.StatusInternalServerError)
}

func (s *Server) accessLog(c *gin.Context) {
	start := time.Now()
	c.Next()
	if p := c.Request.URL.Path; p == "/healthz" || p == "/readyz" {
		return
	}
	s.log.InfoContext(c.Request.Context(), "request",
		"method", c.Request.Method, "route", c.FullPath(), "status", c.Writer.Status(),
		"duration_ms", time.Since(start).Milliseconds(), "request_id", c.GetString(RequestIDKey))
}

// metricsHandler serves Prometheus metrics on the private metrics address only,
// so they are never reachable through the public listener.
func metricsHandler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", promhttp.Handler())
	return mux
}

// Run serves until ctx is cancelled, then shuts down gracefully.
// Metrics are served on cfg.MetricsAddr when set.
func (s *Server) Run(ctx context.Context) error {
	if s.cfg.MetricsAddr != "" {
		metrics := &http.Server{Addr: s.cfg.MetricsAddr, Handler: metricsHandler(), ReadHeaderTimeout: 5 * time.Second}
		go func() {
			if err := metrics.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				s.log.Error("metrics server failed", "err", err)
			}
		}()
		defer func() { _ = metrics.Close() }()
	}
	srv := &http.Server{
		Addr:              s.cfg.HTTPAddr,
		Handler:           s.Engine,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return context.WithoutCancel(ctx) },
	}
	errc := make(chan error, 1)
	go func() {
		s.log.Info("http server listening", "addr", s.cfg.HTTPAddr)
		errc <- srv.ListenAndServe()
	}()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-errc; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
