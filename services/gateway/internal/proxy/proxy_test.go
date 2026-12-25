package proxy_test

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/pkg/tlsx"
	"github.com/Atelier-Epita/intranet/pkg/tlsx/tlstest"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/config"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/proxy"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/testutil"
)

func upstream(t *testing.T, name string) *httptest.Server {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/slow/x" {
			time.Sleep(300 * time.Millisecond)
		}
		_ = json.NewEncoder(w).Encode(map[string]string{
			"upstream": name, "path": r.URL.RequestURI(), "cookie": r.Header.Get("Cookie"),
			"auth": r.Header.Get("Authorization"), "xff": r.Header.Get("X-Forwarded-For"),
			"proto": r.Header.Get("X-Forwarded-Proto"),
		})
	}))
	t.Cleanup(s.Close)
	return s
}

func engine(t *testing.T) *gin.Engine {
	a, b := upstream(t, "a"), upstream(t, "b")
	down := httptest.NewServer(http.NotFoundHandler())
	down.Close()
	routes, err := config.ParseRoutes("/v1/a=" + a.URL + ",/v1/a/b=" + b.URL + ",/v1/down=" + down.URL + ",/v1/slow=" + a.URL)
	if err != nil {
		t.Fatal(err)
	}
	p := proxy.New(routes, 100*time.Millisecond, testkit.Logger())
	gin.SetMode(gin.TestMode)
	e := gin.New()
	e.Use(httpx.RequestID(), httpx.Problems(testkit.Logger()), func(c *gin.Context) {
		c.Request = c.Request.WithContext(principal.WithContext(c.Request.Context(), principal.Anonymous("203.0.113.9", "")))
	})
	e.NoRoute(p.Handler)
	return e
}

func call(e *gin.Engine, path string) (*testutil.Recorder, map[string]string) {
	return send(e, httptest.NewRequest(http.MethodGet, path, nil))
}

func send(e *gin.Engine, r *http.Request) (*testutil.Recorder, map[string]string) {
	w := testutil.NewRecorder()
	r.Header.Set("Cookie", "atl_session=secret")
	r.Header.Set("Authorization", "Bearer atl_x_y")
	r.Header.Set("X-Forwarded-For", "1.2.3.4")
	e.ServeHTTP(w, r)
	var out map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w, out
}

func TestRouting(t *testing.T) {
	e := engine(t)
	_, out := call(e, "/v1/a/x?q=1")
	if out["upstream"] != "a" || out["path"] != "/v1/a/x?q=1" || out["cookie"] != "" || out["auth"] != "" || out["xff"] != "203.0.113.9" {
		t.Fatalf("a: %v", out)
	}
	if _, out := call(e, "/v1/a/b/c"); out["upstream"] != "b" {
		t.Fatalf("longest prefix: %v", out)
	}
	if _, out := call(e, "/v1/a"); out["upstream"] != "a" || out["proto"] != "http" {
		t.Fatalf("exact prefix: %v", out)
	}
	if _, out := send(e, httptest.NewRequest(http.MethodGet, "https://gw.test/v1/a", nil)); out["proto"] != "https" {
		t.Fatalf("tls: %v", out)
	}
}

func TestCanceledClient(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	w, _ := send(engine(t), httptest.NewRequestWithContext(ctx, http.MethodGet, "/v1/a/x", nil))
	if w.Code == http.StatusBadGateway || w.Header().Get("Content-Type") == "application/problem+json" {
		t.Fatalf("canceled request must not get an upstream problem: %d %s", w.Code, w.Body)
	}
}

func TestErrors(t *testing.T) {
	e := engine(t)
	for path, want := range map[string]int{"/v1/ab": 503, "/v1/unknown": 503, "/v1/down/x": 502, "/v1/slow/x": 504} {
		w, _ := call(e, path)
		var p problem.Problem
		_ = json.Unmarshal(w.Body.Bytes(), &p)
		if w.Code != want || p.Status != want || w.Header().Get("Content-Type") != "application/problem+json" {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body)
		}
	}
}

// TestErrorLogHidesTokens: the token of a personal calendar never reaches the logs.
func TestErrorLogHidesTokens(t *testing.T) {
	down := httptest.NewServer(http.NotFoundHandler())
	down.Close()
	routes, err := config.ParseRoutes("/v1/public/calendar=" + down.URL)
	if err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	e := gin.New()
	e.NoRoute(proxy.New(routes, time.Second, slog.New(slog.NewTextHandler(&logs, nil))).Handler)
	if w, _ := call(e, "/v1/public/calendar/s3cret.ics"); w.Code != http.StatusBadGateway {
		t.Fatalf("status %d", w.Code)
	}
	if out := logs.String(); strings.Contains(out, "s3cret") || !strings.Contains(out, "/v1/public/calendar/*") {
		t.Fatalf("logs: %s", out)
	}
}

// TestUpstreamCA: https upstreams are verified with INTERNAL_CA_FILE.
func TestUpstreamCA(t *testing.T) {
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	http.DefaultTransport = old.(*http.Transport).Clone()
	f := tlstest.Issue(t, "127.0.0.1")
	cert, err := tls.LoadX509KeyPair(f.Cert, f.Key)
	if err != nil {
		t.Fatal(err)
	}
	up := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	up.TLS = &tls.Config{Certificates: []tls.Certificate{cert}}
	up.StartTLS()
	defer up.Close()
	routes, err := config.ParseRoutes("/v1/a=" + up.URL)
	if err != nil {
		t.Fatal(err)
	}
	status := func() int {
		e := gin.New()
		e.NoRoute(proxy.New(routes, time.Second, testkit.Logger()).Handler)
		w, _ := call(e, "/v1/a")
		return w.Code
	}
	if got := status(); got != http.StatusBadGateway {
		t.Fatalf("unknown authority: %d", got)
	}
	if err := tlsx.TrustCA(f.CA); err != nil {
		t.Fatal(err)
	}
	if got := status(); got != http.StatusOK {
		t.Fatalf("trusted authority: %d", got)
	}
}
