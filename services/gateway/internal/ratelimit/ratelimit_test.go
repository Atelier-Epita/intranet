package ratelimit_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/config"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/kv"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/ratelimit"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/testutil"
)

var cfg = config.RateLimits{Enabled: true, Window: time.Minute, Auth: 2, Public: 3, Anonymous: 4, Authenticated: 5, AuthFailures: 1}

func TestAllowWindows(t *testing.T) {
	c, _ := testutil.Valkey(t)
	l := ratelimit.New(c, cfg, testkit.Logger())
	now := time.Date(2026, 1, 1, 10, 0, 10, 0, time.UTC)
	l.Now = func() time.Time { return now }
	ctx := context.Background()
	for i := range 3 {
		r := l.Allow(ctx, "r", "ip", 2)
		if r.Allowed != (i < 2) {
			t.Fatalf("hit %d: %+v", i, r)
		}
		if i == 2 && (r.RetryAfter != 50*time.Second || r.Remaining != 0) {
			t.Fatalf("retry: %+v", r)
		}
	}
	now = now.Add(time.Minute)
	if !l.Allow(ctx, "r", "ip", 2).Allowed {
		t.Fatal("new window must reset")
	}
	if !l.Allow(ctx, "r", "ip", 0).Allowed {
		t.Fatal("limit 0 is unlimited")
	}
	if l.AuthFailure(ctx, "ip").Allowed != true || l.AuthFailure(ctx, "ip").Allowed {
		t.Fatal("auth failures")
	}
}

func TestFailOpen(t *testing.T) {
	l := ratelimit.New(&kv.Client{}, cfg, testkit.Logger())
	for range 10 {
		if !l.Allow(context.Background(), "r", "ip", 1).Allowed {
			t.Fatal("must fail open")
		}
	}
	c, m := testutil.Valkey(t)
	l = ratelimit.New(c, cfg, testkit.Logger())
	m.Close()
	if !l.Allow(context.Background(), "r", "ip", 1).Allowed {
		t.Fatal("must fail open on errors")
	}
	off := cfg
	off.Enabled = false
	if !ratelimit.New(&kv.Client{}, off, testkit.Logger()).Allow(context.Background(), "r", "ip", 1).Allowed {
		t.Fatal("disabled")
	}
}

func TestRule(t *testing.T) {
	l := ratelimit.New(&kv.Client{}, cfg, testkit.Logger())
	user := principal.Principal{ID: "u", Kind: principal.KindUser}
	cases := []struct {
		path  string
		p     principal.Principal
		rule  string
		limit int
	}{
		{"/v1/auth/login", principal.Principal{Kind: principal.KindAnonymous}, "auth", 2},
		{"/v1/public/settings", principal.Principal{Kind: principal.KindAnonymous}, "public", 3},
		{"/v1/members", principal.Principal{Kind: principal.KindAnonymous}, "anon", 4},
		{"/v1/auth/me", user, "user", 5},
	}
	for _, c := range cases {
		rule, _, limit := l.Rule(c.path, c.p, "ip")
		if rule != c.rule || limit != c.limit {
			t.Fatalf("%s: %s %d", c.path, rule, limit)
		}
	}
}

func TestMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := testutil.Valkey(t)
	l := ratelimit.New(c, cfg, testkit.Logger())
	e := gin.New()
	e.Use(l.Middleware())
	e.Any("/v1/auth/x", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	var codes []int
	for range 3 {
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/v1/auth/x", nil))
		codes = append(codes, w.Code)
		if w.Code == http.StatusTooManyRequests && w.Header().Get("Retry-After") == "" {
			t.Fatal("missing Retry-After")
		}
	}
	if codes[0] != 204 || codes[1] != 204 || codes[2] != 429 {
		t.Fatalf("codes: %v", codes)
	}
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest(http.MethodOptions, "/v1/auth/x", nil))
	if w.Code != http.StatusNoContent {
		t.Fatalf("preflight limited: %d", w.Code)
	}
}
