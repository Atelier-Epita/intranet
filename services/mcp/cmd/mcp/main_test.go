package main

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Atelier-Epita/intranet/services/mcp/internal/config"
)

func TestNewServerServesHealthAndMetadata(t *testing.T) {
	gw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	defer gw.Close()
	t.Setenv("APP_ENV", "development")
	t.Setenv("GATEWAY_URL", gw.URL)
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	srv, err := newServer(cfg, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]int{"/readyz": 200, "/healthz": 200, "/.well-known/oauth-protected-resource/mcp": 200, "/mcp": 401} {
		w := httptest.NewRecorder()
		srv.Engine.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != want {
			t.Errorf("%s = %d, want %d", path, w.Code, want)
		}
	}
}

func TestNewServerRejectsBadProxies(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("TRUSTED_PROXIES", "not-a-cidr")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := newServer(cfg, slog.New(slog.DiscardHandler)); err == nil {
		t.Error("invalid TRUSTED_PROXIES accepted")
	}
}

func TestGatewayCheck(t *testing.T) {
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) }))
	defer bad.Close()
	if err := gatewayCheck(bad.URL)(context.Background()); err == nil {
		t.Error("503 gateway reported ready")
	}
	bad.Close()
	if err := gatewayCheck(bad.URL)(context.Background()); err == nil {
		t.Error("unreachable gateway reported ready")
	}
	if err := gatewayCheck("http://bad host")(context.Background()); err == nil {
		t.Error("invalid URL reported ready")
	}
}

func TestRunFailsOnInvalidConfig(t *testing.T) {
	t.Setenv("APP_ENV", "nope")
	if err := run(context.Background()); err == nil {
		t.Error("invalid APP_ENV accepted")
	}
}
