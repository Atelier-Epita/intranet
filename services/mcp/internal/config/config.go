// Package config loads the MCP service settings from env vars.
package config

import (
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
)

// Config is the MCP service configuration.
type Config struct {
	config.Common
	// GatewayURL is the internal base URL of the gateway every tool call goes through.
	GatewayURL string
	// ResourceURL is the public URL of the /mcp endpoint (OAuth resource identifier).
	ResourceURL string
	// IssuerURL is the OAuth authorization server (Keycloak realm); empty disables OAuth tokens.
	IssuerURL string
	// Audience is the access token audience required for OAuth tokens.
	Audience string
	// Scopes are advertised in the protected resource metadata and the 401 challenge.
	Scopes []string
	// AllowedOrigins are the browser origins accepted on /mcp (others get 403).
	AllowedOrigins []string
	// TrustedProxies are the CIDRs allowed to set X-Forwarded-For.
	TrustedProxies []string
	// DevTokens accepts gateway dev login session IDs as bearer tokens (development only).
	DevTokens bool
	// WebURL is the web app base URL, shown when an action needs the browser (step-up).
	WebURL string
	// DocsURL documents how to connect (resource_documentation).
	DocsURL         string
	UpstreamTimeout time.Duration
	// TokenCacheTTL caches successful gateway validations of opaque tokens.
	TokenCacheTTL time.Duration
	// MaxResultBytes bounds the text returned by one tool call.
	MaxResultBytes int
	// DefaultLimit is the page size used when a list call gives none.
	DefaultLimit int
}

// Load reads and validates the configuration.
func Load() (Config, error) {
	var l config.Loader
	c := Config{Common: config.LoadCommon(&l, "mcp")}
	if c.HTTPAddr == ":8080" {
		c.HTTPAddr = l.String("HTTP_ADDR", ":8096")
	}
	if c.MetricsAddr == ":9090" {
		c.MetricsAddr = l.String("METRICS_ADDR", ":9196")
	}
	c.GatewayURL = strings.TrimSuffix(l.String("GATEWAY_URL", "http://localhost:8080"), "/")
	c.ResourceURL = l.String("MCP_RESOURCE_URL", "http://localhost:8096/mcp")
	c.IssuerURL = l.String("OIDC_ISSUER_URL", "")
	c.Audience = l.String("MCP_AUDIENCE", c.ResourceURL)
	c.Scopes = l.List("MCP_SCOPES", []string{"mcp"})
	c.AllowedOrigins = l.List("MCP_ALLOWED_ORIGINS", nil)
	c.TrustedProxies = l.List("TRUSTED_PROXIES", nil)
	c.DevTokens = l.Bool("MCP_DEV_TOKENS", false)
	c.WebURL = strings.TrimSuffix(l.String("WEB_URL", "http://localhost:3000"), "/")
	c.DocsURL = l.String("MCP_DOCS_URL", "")
	c.UpstreamTimeout = l.Duration("UPSTREAM_TIMEOUT", 30*time.Second)
	c.TokenCacheTTL = l.Duration("TOKEN_CACHE_TTL", 30*time.Second)
	c.MaxResultBytes = l.Int("MCP_MAX_RESULT_BYTES", 24000)
	c.DefaultLimit = l.Int("MCP_DEFAULT_LIMIT", 10)
	return c, errors.Join(l.Err(), c.validate())
}

func (c Config) validate() error {
	var errs []error
	if c.DevTokens && c.Env != config.EnvDevelopment {
		errs = append(errs, errors.New("MCP_DEV_TOKENS is only allowed with APP_ENV=development"))
	}
	for k, v := range map[string]string{"GATEWAY_URL": c.GatewayURL, "MCP_RESOURCE_URL": c.ResourceURL} {
		if u, err := url.Parse(v); err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			errs = append(errs, errors.New(k+" must be an absolute http(s) URL"))
		}
	}
	if c.IsProduction() && (c.IssuerURL == "" || !strings.HasPrefix(c.ResourceURL, "https://")) {
		errs = append(errs, errors.New("OIDC_ISSUER_URL and an https MCP_RESOURCE_URL are required in production"))
	}
	if c.UpstreamTimeout <= 0 || c.TokenCacheTTL < 0 || c.MaxResultBytes < 1024 || c.DefaultLimit < 1 {
		errs = append(errs, errors.New("UPSTREAM_TIMEOUT, TOKEN_CACHE_TTL, MCP_MAX_RESULT_BYTES (>= 1024) or MCP_DEFAULT_LIMIT invalid"))
	}
	return errors.Join(errs...)
}

// MetadataURL returns the RFC 9728 metadata URL of the resource (path-suffixed form).
func (c Config) MetadataURL() string {
	u, _ := url.Parse(c.ResourceURL)
	return u.Scheme + "://" + u.Host + "/.well-known/oauth-protected-resource" + strings.TrimSuffix(u.Path, "/")
}
