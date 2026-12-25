// Package config loads the gateway settings from env vars.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
)

// DefaultRoutes is the local routing table (services run on the host).
const DefaultRoutes = "/v1/authz=http://localhost:8081,/v1/members=http://localhost:8082," +
	"/v1/audit=http://localhost:8083,/v1/public/settings=http://localhost:8081," +
	"/v1/files=http://localhost:8084,/v1/inventory=http://localhost:8085," +
	"/v1/events=http://localhost:8086,/v1/public/events=http://localhost:8086," +
	"/v1/public/calendar=http://localhost:8086,/v1/public/calendar.ics=http://localhost:8086," +
	"/v1/borrowing=http://localhost:8087,/v1/projects=http://localhost:8088," +
	"/v1/finance=http://localhost:8091,/v1/bank=http://localhost:8092,/v1/notifications=http://localhost:8089," +
	"/v1/search=http://localhost:8093,/v1/devices=http://localhost:8094,/v1/sales=http://localhost:8095," +
	"/v1/discord=http://localhost:8098,/v1/shortlinks=http://localhost:8099"

// Route maps a path prefix to an upstream base URL.
type Route struct {
	Prefix   string
	Upstream *url.URL
}

// OIDC holds the OpenID Connect client settings.
type OIDC struct {
	IssuerURL             string
	ClientID              string
	ClientSecret          string
	RedirectURL           string
	PostLogoutRedirectURL string
	Scopes                []string
}

// Enabled reports whether OIDC login is configured.
func (o OIDC) Enabled() bool { return o.IssuerURL != "" }

// RateLimits holds the per-window request limits (0 disables a rule).
type RateLimits struct {
	Enabled       bool
	Window        time.Duration
	Auth          int
	Public        int
	Anonymous     int
	Authenticated int
	AuthFailures  int
}

// Config is the gateway configuration.
type Config struct {
	config.Common
	ValkeyAddr      string
	ValkeyPassword  string
	ValkeyTLS       config.TLS
	Kafka           config.Kafka
	SigningKey      string
	AuthzURL        string
	Routes          []Route
	UpstreamTimeout time.Duration
	WebOrigins      []string
	WebURL          string
	// TrustedProxies are the CIDRs whose X-Forwarded-For is believed: the edge proxy and the web server.
	TrustedProxies []string
	MaxBodyBytes   int64
	DevLogin       bool
	DevUsername    string
	DevPassword    string
	OIDC           OIDC
	// OAuthAudiences are the access token audiences accepted as bearer tokens (e.g. the MCP server URL).
	OAuthAudiences []string
	// StepUpACR is the session ACR set by a successful second factor step-up.
	StepUpACR        string
	SessionIdle      time.Duration
	SessionAbsolute  time.Duration
	CookieSecure     bool
	FlowTTL          time.Duration
	APIKeyCacheTTL   time.Duration
	RateLimits       RateLimits
	PublicCacheTTL   time.Duration
	PublicCacheBytes int
	EventBuffer      int
}

// DevLoginEnabled reports whether the dev login endpoint is served.
func (c Config) DevLoginEnabled() bool { return c.DevLogin && c.Env == config.EnvDevelopment }

// Load reads and validates the configuration.
func Load() (Config, error) {
	var l config.Loader
	c := Config{Common: config.LoadCommon(&l, "gateway")}
	c.ValkeyAddr = l.String("VALKEY_ADDR", "localhost:6379")
	c.ValkeyPassword = l.String("VALKEY_PASSWORD", "")
	c.ValkeyTLS = config.LoadTLS(&l, "VALKEY")
	c.Kafka = config.LoadKafka(&l)
	c.SigningKey = l.Require("PRINCIPAL_SIGNING_KEY")
	c.AuthzURL = l.String("AUTHZ_URL", "http://localhost:8081")
	rawRoutes := l.String("GATEWAY_ROUTES", DefaultRoutes)
	c.UpstreamTimeout = l.Duration("UPSTREAM_TIMEOUT", 30*time.Second)
	c.WebOrigins = l.List("WEB_ORIGINS", []string{"http://localhost:3000"})
	c.WebURL = strings.TrimSuffix(l.String("WEB_URL", first(c.WebOrigins)), "/")
	c.TrustedProxies = l.List("TRUSTED_PROXIES", nil)
	c.MaxBodyBytes = int64(l.Int("MAX_BODY_BYTES", 10<<20))
	c.DevLogin = l.Bool("AUTH_DEV_LOGIN", false)
	c.DevUsername = l.String("AUTH_DEV_USERNAME", "admin")
	c.DevPassword = l.String("AUTH_DEV_PASSWORD", "admin")
	c.OIDC = OIDC{
		IssuerURL:             l.String("OIDC_ISSUER_URL", ""),
		ClientID:              l.String("OIDC_CLIENT_ID", "intranet"),
		ClientSecret:          l.String("OIDC_CLIENT_SECRET", ""),
		RedirectURL:           l.String("OIDC_REDIRECT_URL", "http://localhost:8080/v1/auth/callback"),
		PostLogoutRedirectURL: l.String("OIDC_POST_LOGOUT_REDIRECT_URL", c.WebURL+"/"),
		Scopes:                l.List("OIDC_SCOPES", []string{"openid", "profile", "email"}),
	}
	c.OAuthAudiences = l.List("OAUTH_AUDIENCES", nil)
	c.StepUpACR = l.String("OIDC_STEP_UP_ACR", "passkey")
	c.SessionIdle = l.Duration("SESSION_IDLE_TIMEOUT", 2*time.Hour)
	c.SessionAbsolute = l.Duration("SESSION_ABSOLUTE_LIFETIME", 12*time.Hour)
	c.CookieSecure = l.Bool("SESSION_COOKIE_SECURE", c.Env != config.EnvDevelopment)
	c.FlowTTL = l.Duration("AUTH_FLOW_TTL", 10*time.Minute)
	c.APIKeyCacheTTL = l.Duration("APIKEY_CACHE_TTL", time.Minute)
	c.RateLimits = RateLimits{
		Enabled:       l.Bool("RATE_LIMIT_ENABLED", true),
		Window:        l.Duration("RATE_LIMIT_WINDOW", time.Minute),
		Auth:          l.Int("RATE_LIMIT_AUTH", 30),
		Public:        l.Int("RATE_LIMIT_PUBLIC", 300),
		Anonymous:     l.Int("RATE_LIMIT_ANONYMOUS", 120),
		Authenticated: l.Int("RATE_LIMIT_AUTHENTICATED", 1200),
		AuthFailures:  l.Int("RATE_LIMIT_AUTH_FAILURES", 10),
	}
	c.PublicCacheTTL = l.Duration("PUBLIC_CACHE_TTL", 30*time.Second)
	c.PublicCacheBytes = l.Int("PUBLIC_CACHE_MAX_BYTES", 1<<20)
	c.EventBuffer = l.Int("EVENT_BUFFER", 1024)

	routes, err := ParseRoutes(rawRoutes)
	c.Routes = routes
	return c, errors.Join(l.Err(), err, c.validate())
}

func (c Config) validate() error {
	var errs []error
	if c.DevLogin && c.IsProduction() {
		errs = append(errs, errors.New("AUTH_DEV_LOGIN must not be enabled with APP_ENV=production"))
	}
	if c.IsProduction() {
		if !c.CookieSecure {
			errs = append(errs, errors.New("SESSION_COOKIE_SECURE cannot be false in production"))
		}
		if !c.OIDC.Enabled() || c.OIDC.ClientSecret == "" {
			errs = append(errs, errors.New("OIDC_ISSUER_URL and OIDC_CLIENT_SECRET are required in production"))
		}
		errs = append(errs, c.ValidateKafka(c.Kafka),
			c.RequireSecure(c.ValkeyPassword != "", "production needs VALKEY_PASSWORD"))
	}
	if len(c.OAuthAudiences) > 0 && !c.OIDC.Enabled() {
		errs = append(errs, errors.New("OAUTH_AUDIENCES needs OIDC_ISSUER_URL"))
	}
	for _, o := range c.WebOrigins {
		if u, err := url.Parse(o); err != nil || u.Host == "" || u.Path != "" || !httpScheme(u) {
			errs = append(errs, fmt.Errorf("WEB_ORIGINS: invalid origin %q", o))
		}
	}
	if c.SessionIdle <= 0 || c.SessionAbsolute < c.SessionIdle {
		errs = append(errs, errors.New("SESSION_IDLE_TIMEOUT must be > 0 and <= SESSION_ABSOLUTE_LIFETIME"))
	}
	if c.MaxBodyBytes <= 0 || c.RateLimits.Window <= 0 || c.EventBuffer <= 0 {
		errs = append(errs, errors.New("MAX_BODY_BYTES, RATE_LIMIT_WINDOW and EVENT_BUFFER must be > 0"))
	}
	return errors.Join(errs...)
}

// ParseRoutes parses "prefix=url,prefix=url", sorted by decreasing prefix length.
func ParseRoutes(s string) ([]Route, error) {
	var out []Route
	for item := range strings.SplitSeq(s, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		prefix, raw, ok := strings.Cut(item, "=")
		prefix = strings.TrimSuffix(strings.TrimSpace(prefix), "/")
		u, err := url.Parse(strings.TrimSpace(raw))
		if !ok || !strings.HasPrefix(prefix, "/v1/") || err != nil || u.Host == "" || !httpScheme(u) {
			return nil, fmt.Errorf("GATEWAY_ROUTES: invalid route %q", item)
		}
		if strings.HasPrefix(prefix, "/v1/auth/") || prefix == "/v1/auth" {
			return nil, fmt.Errorf("GATEWAY_ROUTES: %q is reserved for the gateway", prefix)
		}
		out = append(out, Route{Prefix: prefix, Upstream: u})
	}
	sort.SliceStable(out, func(i, j int) bool { return len(out[i].Prefix) > len(out[j].Prefix) })
	return out, nil
}

func httpScheme(u *url.URL) bool { return u.Scheme == "http" || u.Scheme == "https" }

func first(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}
