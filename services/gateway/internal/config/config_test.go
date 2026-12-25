package config

import (
	"strings"
	"testing"
	"time"
)

const key = "ZGV2LW9ubHktZWQyNTUxOS1zZWVkLTMyLWJ5dGVzISE="

func setEnv(t *testing.T, kv map[string]string) {
	t.Helper()
	for k, v := range kv {
		t.Setenv(k, v)
	}
}

func TestOAuthAudiencesNeedOIDC(t *testing.T) {
	setEnv(t, map[string]string{"APP_ENV": "development", "PRINCIPAL_SIGNING_KEY": key, "OAUTH_AUDIENCES": "https://mcp.example.org/mcp"})
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "OAUTH_AUDIENCES") {
		t.Fatalf("err = %v", err)
	}
	t.Setenv("OIDC_ISSUER_URL", "http://localhost:8180/realms/atelier")
	c, err := Load()
	if err != nil || len(c.OAuthAudiences) != 1 {
		t.Fatalf("config = %+v, err = %v", c.OAuthAudiences, err)
	}
}

func TestLoadDefaults(t *testing.T) {
	setEnv(t, map[string]string{"APP_ENV": "development", "PRINCIPAL_SIGNING_KEY": key, "AUTH_DEV_LOGIN": "true"})
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !c.DevLoginEnabled() || c.CookieSecure || c.OIDC.Enabled() || c.WebURL != "http://localhost:3000" {
		t.Fatalf("unexpected config: %+v", c)
	}
	if len(c.Routes) != 20 || c.Routes[0].Prefix != "/v1/public/calendar.ics" {
		t.Fatalf("routes not sorted by length: %+v", c.Routes)
	}
	finance, notifications, search, devices, sales, discord, shortlinks := false, false, false, false, false, false, false
	for _, r := range c.Routes {
		finance = finance || r.Prefix == "/v1/finance" && r.Upstream.String() == "http://localhost:8091"
		notifications = notifications || r.Prefix == "/v1/notifications" && r.Upstream.String() == "http://localhost:8089"
		search = search || r.Prefix == "/v1/search" && r.Upstream.String() == "http://localhost:8093"
		devices = devices || r.Prefix == "/v1/devices" && r.Upstream.String() == "http://localhost:8094"
		sales = sales || r.Prefix == "/v1/sales" && r.Upstream.String() == "http://localhost:8095"
		discord = discord || r.Prefix == "/v1/discord" && r.Upstream.String() == "http://localhost:8098"
		shortlinks = shortlinks || r.Prefix == "/v1/shortlinks" && r.Upstream.String() == "http://localhost:8099"
		if strings.HasPrefix(r.Prefix, "/internal") {
			t.Fatalf("internal route exposed: %+v", r)
		}
	}
	if !finance || !notifications || !search || !devices || !sales || !discord || !shortlinks {
		t.Fatalf("finance, notifications, search, devices, sales, discord or shortlinks route missing: %+v", c.Routes)
	}
	if c.SessionIdle != 2*time.Hour || c.RateLimits.Window != time.Minute || c.OIDC.PostLogoutRedirectURL != "http://localhost:3000/" {
		t.Fatalf("defaults: %+v", c)
	}
}

func TestDevLoginRefusedInProduction(t *testing.T) {
	setEnv(t, map[string]string{
		"APP_ENV": "production", "PRINCIPAL_SIGNING_KEY": key, "AUTH_DEV_LOGIN": "true",
		"OIDC_ISSUER_URL": "https://sso.example.org/realms/atelier", "OIDC_CLIENT_SECRET": "s",
	})
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "AUTH_DEV_LOGIN") {
		t.Fatalf("expected refusal, got %v", err)
	}
}

func TestProductionRequirements(t *testing.T) {
	setEnv(t, map[string]string{"APP_ENV": "production", "PRINCIPAL_SIGNING_KEY": key, "SESSION_COOKIE_SECURE": "false"})
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "OIDC_ISSUER_URL") || !strings.Contains(err.Error(), "SESSION_COOKIE_SECURE") {
		t.Fatalf("expected production errors, got %v", err)
	}
	setEnv(t, map[string]string{"SESSION_COOKIE_SECURE": "true",
		"OIDC_ISSUER_URL": "https://sso.example.org/realms/atelier", "OIDC_CLIENT_SECRET": "s"})
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "KAFKA_TLS") || !strings.Contains(err.Error(), "VALKEY_PASSWORD") {
		t.Fatalf("clear Kafka and Valkey accepted: %v", err)
	}
	t.Setenv("ALLOW_INSECURE_INTERNAL", "true")
	if _, err := Load(); err != nil {
		t.Fatalf("explicit opt-out: %v", err)
	}
	t.Setenv("ALLOW_INSECURE_INTERNAL", "")
	setEnv(t, map[string]string{"KAFKA_TLS": "true", "KAFKA_SASL_USERNAME": "gateway", "KAFKA_SASL_PASSWORD": "p", "VALKEY_PASSWORD": "p"})
	c, err := Load()
	if err != nil || c.DevLoginEnabled() || !c.CookieSecure {
		t.Fatalf("production: %v %+v", err, c)
	}
}

func TestDevLoginOnlyInDevelopment(t *testing.T) {
	setEnv(t, map[string]string{"APP_ENV": "test", "PRINCIPAL_SIGNING_KEY": key, "AUTH_DEV_LOGIN": "true"})
	c, err := Load()
	if err != nil || c.DevLoginEnabled() {
		t.Fatalf("dev login must stay off outside development: %v", err)
	}
}

func TestInvalidValues(t *testing.T) {
	setEnv(t, map[string]string{
		"APP_ENV": "development", "WEB_ORIGINS": "http://localhost:3000/path,ftp://x",
		"SESSION_IDLE_TIMEOUT": "10h", "SESSION_ABSOLUTE_LIFETIME": "1h", "MAX_BODY_BYTES": "0",
		"GATEWAY_ROUTES": "nope",
	})
	_, err := Load()
	for _, want := range []string{"PRINCIPAL_SIGNING_KEY", "WEB_ORIGINS", "SESSION_IDLE_TIMEOUT", "MAX_BODY_BYTES", "GATEWAY_ROUTES"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("missing %s error: %v", want, err)
		}
	}
}

func TestNoWebOrigins(t *testing.T) {
	setEnv(t, map[string]string{"APP_ENV": "development", "PRINCIPAL_SIGNING_KEY": key, "WEB_ORIGINS": ","})
	c, err := Load()
	if err != nil || len(c.WebOrigins) != 0 || c.WebURL != "" || c.OIDC.PostLogoutRedirectURL != "/" {
		t.Fatalf("empty origins: %v %+v", err, c)
	}
}

func TestParseRoutes(t *testing.T) {
	r, err := ParseRoutes(" /v1/a=http://a:1 , /v1/a/b/=https://b , ")
	if err != nil || len(r) != 2 || r[0].Prefix != "/v1/a/b" || r[0].Upstream.Host != "b" {
		t.Fatalf("routes: %+v %v", r, err)
	}
	for _, bad := range []string{"/x=http://a", "/v1/a", "/v1/a=a", "/v1/auth/x=http://a", "/v1/auth=http://a", "/v1/a=ftp://a", "/internal=http://a"} {
		if _, err := ParseRoutes(bad); err == nil {
			t.Fatalf("%q accepted", bad)
		}
	}
}
