// Package ratelimit implements fixed-window rate limiting in Valkey.
//
// Limits fail open: when Valkey is unavailable requests are let through and a
// throttled warning is logged.
package ratelimit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/config"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/kv"
)

// Result is the outcome of a rate limit check.
type Result struct {
	Allowed    bool
	Limit      int
	Remaining  int
	RetryAfter time.Duration
}

// Limiter counts hits per (rule, subject) in fixed windows.
type Limiter struct {
	kv       *kv.Client
	cfg      config.RateLimits
	log      *slog.Logger
	lastWarn atomic.Int64
	// Now returns the current time (tests).
	Now func() time.Time
}

// New returns a limiter.
func New(k *kv.Client, cfg config.RateLimits, log *slog.Logger) *Limiter {
	return &Limiter{kv: k, cfg: cfg, log: log, Now: time.Now}
}

// Allow records a hit and reports whether it is within limit (limit <= 0 means unlimited).
func (l *Limiter) Allow(ctx context.Context, rule, subject string, limit int) Result {
	if !l.cfg.Enabled || limit <= 0 {
		return Result{Allowed: true, Limit: limit, Remaining: limit}
	}
	now := l.Now()
	win := l.cfg.Window
	slot := now.UnixNano() / int64(win)
	retry := time.Duration((slot+1)*int64(win) - now.UnixNano())
	h := sha256.Sum256([]byte(subject))
	key := kv.Prefix + "rl:" + rule + ":" + hex.EncodeToString(h[:12]) + ":" + strconv.FormatInt(slot, 10)

	c, err := l.kv.Get()
	if err != nil {
		l.warn(ctx, err)
		return Result{Allowed: true, Limit: limit, Remaining: limit}
	}
	res := c.DoMulti(ctx, c.B().Incr().Key(key).Build(), c.B().Pexpire().Key(key).Milliseconds(win.Milliseconds()).Build())
	n, err := res[0].AsInt64()
	if err != nil {
		l.warn(ctx, err)
		return Result{Allowed: true, Limit: limit, Remaining: limit}
	}
	return Result{Allowed: n <= int64(limit), Limit: limit, Remaining: max(0, limit-int(n)), RetryAfter: retry}
}

func (l *Limiter) warn(ctx context.Context, err error) {
	now := time.Now().Unix()
	if last := l.lastWarn.Load(); now-last >= 10 && l.lastWarn.CompareAndSwap(last, now) {
		l.log.WarnContext(ctx, "rate limiter unavailable, failing open", "err", err)
	}
}

// Rule returns the rule name, subject and limit applying to a request.
func (l *Limiter) Rule(path string, p principal.Principal, ip string) (string, string, int) {
	switch {
	case p.Authenticated():
		return "user", string(p.Kind) + ":" + p.ID, l.cfg.Authenticated
	case strings.HasPrefix(path, "/v1/auth/"):
		return "auth", ip, l.cfg.Auth
	case strings.HasPrefix(path, "/v1/public/"):
		return "public", ip, l.cfg.Public
	}
	return "anon", ip, l.cfg.Anonymous
}

// AuthFailure records a failed authentication from ip and reports whether more are allowed.
func (l *Limiter) AuthFailure(ctx context.Context, ip string) Result {
	return l.Allow(ctx, "authfail", ip, l.cfg.AuthFailures)
}

// Reject aborts the request with 429 and Retry-After.
func Reject(c *gin.Context, r Result) {
	c.Header("Retry-After", strconv.Itoa(int(math.Ceil(r.RetryAfter.Seconds()))))
	httpx.Fail(c, problem.TooManyRequests())
}

// Middleware limits requests per principal (authenticated) or per client IP.
// It must run after the identity middleware.
func (l *Limiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodOptions {
			c.Next()
			return
		}
		rule, subject, limit := l.Rule(c.Request.URL.Path, principal.FromContext(c.Request.Context()), c.ClientIP())
		r := l.Allow(c.Request.Context(), rule, subject, limit)
		if limit > 0 && l.cfg.Enabled {
			c.Header("X-RateLimit-Limit", strconv.Itoa(r.Limit))
			c.Header("X-RateLimit-Remaining", strconv.Itoa(r.Remaining))
		}
		if !r.Allowed {
			Reject(c, r)
			return
		}
		c.Next()
	}
}
