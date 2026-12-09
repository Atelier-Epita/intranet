package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != ":8096" || c.MetricsAddr != ":9196" || c.GatewayURL != "http://localhost:8080" ||
		c.Audience != c.ResourceURL || c.Scopes[0] != "mcp" || c.DefaultLimit != 10 || c.TokenCacheTTL != 30*time.Second {
		t.Errorf("config = %+v", c)
	}
	if got := c.MetadataURL(); got != "http://localhost:8096/.well-known/oauth-protected-resource/mcp" {
		t.Errorf("MetadataURL = %s", got)
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("MCP_RESOURCE_URL", "https://mcp.example.org/")
	t.Setenv("OIDC_ISSUER_URL", "https://auth.example.org/realms/atelier")
	t.Setenv("GATEWAY_URL", "http://gateway:8080/")
	t.Setenv("HTTP_ADDR", ":9000")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.GatewayURL != "http://gateway:8080" || c.HTTPAddr != ":9000" {
		t.Errorf("config = %+v", c)
	}
	if got := c.MetadataURL(); got != "https://mcp.example.org/.well-known/oauth-protected-resource" {
		t.Errorf("MetadataURL = %s", got)
	}
}

func TestLoadValidation(t *testing.T) {
	cases := map[string]map[string]string{
		"dev tokens outside development": {"APP_ENV": "test", "MCP_DEV_TOKENS": "true"},
		"production without issuer":      {"APP_ENV": "production", "MCP_RESOURCE_URL": "https://mcp.example.org/mcp"},
		"production over http":           {"APP_ENV": "production", "OIDC_ISSUER_URL": "https://a", "MCP_RESOURCE_URL": "http://x/mcp"},
		"relative gateway":               {"APP_ENV": "development", "GATEWAY_URL": "gateway"},
		"tiny result budget":             {"APP_ENV": "development", "MCP_MAX_RESULT_BYTES": "10"},
		"bad duration":                   {"APP_ENV": "development", "UPSTREAM_TIMEOUT": "soon"},
	}
	for name, env := range cases {
		t.Run(name, func(t *testing.T) {
			for k, v := range env {
				t.Setenv(k, v)
			}
			if _, err := Load(); err == nil || strings.TrimSpace(err.Error()) == "" {
				t.Error("expected an error")
			}
		})
	}
}
