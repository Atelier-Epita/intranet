package config

import (
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	if _, err := Load(); err == nil {
		t.Fatal("missing PRINCIPAL_PUBLIC_KEY must fail")
	}
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "k")
	if _, err := Load(); err == nil {
		t.Fatal("missing CRYPTO_KEK must fail")
	}
	t.Setenv("CRYPTO_KEK", "kek")
	c, err := Load()
	if err != nil || c.HTTPAddr != ":8081" || c.PermifyTenant != "t1" || c.APIKeyPepper != devPepper ||
		c.StepUpMaxAge != 15*time.Minute || c.Keycloak.Enabled() || c.Service != "authz" ||
		c.WebAuthn.RPID != "localhost" || c.WebAuthn.Origins[0] != "http://localhost:3000" || c.KEK.EnvKey != "kek" {
		t.Fatalf("defaults: %+v %v", c, err)
	}
	t.Setenv("KEYCLOAK_URL", "http://kc")
	if _, err := Load(); err == nil {
		t.Fatal("keycloak without credentials must fail")
	}
	t.Setenv("KEYCLOAK_CLIENT_ID", "id")
	t.Setenv("KEYCLOAK_CLIENT_SECRET", "secret")
	t.Setenv("DEFAULT_ROLE_FOR_USERS", "Membre")
	if c, err := Load(); err != nil || !c.Keycloak.Enabled() || c.DefaultRole != "Membre" {
		t.Fatalf("keycloak: %+v %v", c, err)
	}
	t.Setenv("AUTHZ_RECONCILE_INTERVAL", "-1s")
	if _, err := Load(); err == nil {
		t.Fatal("negative interval must fail")
	}
	t.Setenv("AUTHZ_RECONCILE_INTERVAL", "1m")
	t.Setenv("APP_ENV", "production")
	if _, err := Load(); err == nil {
		t.Fatal("production requires a pepper")
	}
	t.Setenv("AUTHZ_APIKEY_PEPPER", "pepper")
	if _, err := Load(); err == nil {
		t.Fatal("production requires the WebAuthn relying party")
	}
	t.Setenv("WEBAUTHN_RP_ID", "intranet.example.org")
	t.Setenv("WEBAUTHN_ORIGINS", "https://intranet.example.org")
	if c, err := Load(); err != nil || c.APIKeyPepper != "pepper" || c.WebAuthn.RPID != "intranet.example.org" {
		t.Fatalf("production: %v", err)
	}
}
