package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

func newTestServer() *Server {
	return New(config.Common{Service: "t", Env: config.EnvTest, HTTPAddr: "127.0.0.1:0", MetricsAddr: "127.0.0.1:0"},
		slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func do(s *Server, method, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	s.Engine.ServeHTTP(w, r)
	return w
}

type input struct {
	DisplayName string `json:"display_name" binding:"required"`
}

func TestProblemsAndBinding(t *testing.T) {
	s := newTestServer()
	s.Engine.POST("/x", func(c *gin.Context) {
		var in input
		if BindJSON(c, &in) {
			c.JSON(http.StatusOK, in)
		}
	})
	s.Engine.GET("/boom", func(c *gin.Context) { Fail(c, errors.New("secret detail")) })
	s.Engine.GET("/nf", func(c *gin.Context) { Fail(c, problem.NotFound("item_not_found", "no item")) })
	s.Engine.GET("/panic", func(*gin.Context) { panic("x") })

	w := do(s, http.MethodPost, "/x", `{}`)
	var p problem.Problem
	_ = json.Unmarshal(w.Body.Bytes(), &p)
	if w.Code != http.StatusUnprocessableEntity || p.Fields["display_name"] != "required" || p.Instance == "" {
		t.Fatalf("validation: %d %s", w.Code, w.Body)
	}
	if w := do(s, http.MethodPost, "/x", `{`); w.Code != http.StatusBadRequest {
		t.Fatalf("malformed: %d", w.Code)
	}
	if w := do(s, http.MethodPost, "/x", `{"display_name":"a"}`); w.Code != http.StatusOK {
		t.Fatalf("ok: %d", w.Code)
	}
	w = do(s, http.MethodGet, "/boom", "")
	if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "secret") {
		t.Fatalf("internal leaked: %s", w.Body)
	}
	if w := do(s, http.MethodGet, "/nf", ""); w.Code != http.StatusNotFound || w.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("not found: %d", w.Code)
	}
	if w := do(s, http.MethodGet, "/panic", ""); w.Code != http.StatusInternalServerError {
		t.Fatalf("panic: %d", w.Code)
	}
}

func TestBindQuery(t *testing.T) {
	s := newTestServer()
	type q struct {
		Limit int `form:"limit" binding:"max=10"`
	}
	s.Engine.GET("/q", func(c *gin.Context) {
		var in q
		if BindQuery(c, &in) {
			c.Status(http.StatusNoContent)
		}
	})
	if w := do(s, http.MethodGet, "/q?limit=11", ""); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("query validation: %d", w.Code)
	}
	if w := do(s, http.MethodGet, "/q?limit=1", ""); w.Code != http.StatusNoContent {
		t.Fatalf("query ok: %d", w.Code)
	}
}

func TestRequestID(t *testing.T) {
	s := newTestServer()
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	r.Header.Set(RequestIDHeader, "valid-request-id-1")
	s.Engine.ServeHTTP(w, r)
	if w.Header().Get(RequestIDHeader) != "valid-request-id-1" {
		t.Fatal("request id not reused")
	}
	w = do(s, http.MethodGet, "/healthz", "")
	if len(w.Header().Get(RequestIDHeader)) != 26 {
		t.Fatal("request id not generated")
	}
}

func TestReadiness(t *testing.T) {
	s := newTestServer()
	s.AddCheck("ok", func(context.Context) error { return nil })
	if w := do(s, http.MethodGet, "/readyz", ""); w.Code != http.StatusOK {
		t.Fatalf("ready: %d", w.Code)
	}
	s.AddCheck("db", func(context.Context) error { return errors.New("down") })
	if w := do(s, http.MethodGet, "/readyz", ""); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("not ready: %d", w.Code)
	}
	if w := do(s, http.MethodGet, "/metrics", ""); w.Code != http.StatusNotFound {
		t.Fatalf("metrics must not be on the public listener: %d", w.Code)
	}
	w := httptest.NewRecorder()
	metricsHandler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("metrics: %d", w.Code)
	}
}

func TestRunShutdown(t *testing.T) {
	s := newTestServer()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() { done <- s.Run(ctx) }()
	time.Sleep(50 * time.Millisecond)
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestToSnake(t *testing.T) {
	if got := jsonName("input.DisplayName.SubID"); got != "display_name.sub_id" {
		t.Fatalf("got %q", got)
	}
}

// TestSpanHidesTokens: the request spans never hold the token of a personal calendar.
func TestSpanHidesTokens(t *testing.T) {
	rec := tracetest.NewSpanRecorder()
	old := otel.GetTracerProvider()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec)))
	t.Cleanup(func() { otel.SetTracerProvider(old) })
	s := newTestServer()
	for path, want := range map[string]string{
		"/v1/public/calendar/s3cret.ics": "/v1/public/calendar/*",
		"/v1/public/settings":            "/v1/public/settings",
		"/v1/members/u1":                 "/v1/members/u1",
	} {
		do(s, http.MethodGet, path, "")
		spans := rec.Ended()
		got := ""
		for _, a := range spans[len(spans)-1].Attributes() {
			if a.Key == "url.path" {
				got = a.Value.AsString()
			}
		}
		if got != want {
			t.Errorf("%s: url.path %q, want %q", path, got, want)
		}
	}
}
