package config

import (
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "pk")
	t.Setenv("CRYPTO_KEK", "kek")
	t.Setenv("MEMBER_PURGE_DELAY", "1h")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != ":8082" || c.PurgeDelay != time.Hour || c.TermStartMonth != 9 || c.DefaultStatus != "active" ||
		c.Google.Enabled() || c.Keycloak.Enabled() || c.Keycloak.GoogleIDP != "google" || c.MongoDatabase != "members" {
		t.Fatalf("defaults: %+v", c)
	}
	if u := c.OwnData; u.Audit != "http://localhost:8083" || u.Devices != "http://localhost:8094" ||
		u.Inventory != "http://localhost:8085" || u.Sales != "http://localhost:8095" {
		t.Fatalf("services of the export: %+v", u)
	}
	t.Setenv("HTTP_ADDR", ":9000")
	if c, _ := Load(); c.HTTPAddr != ":9000" {
		t.Fatal("HTTP_ADDR override")
	}
}

func TestLoadErrors(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("CRYPTO_KEK", "kek")
	t.Setenv("MEMBERSHIP_TERM_START_MONTH", "13")
	t.Setenv("MEMBER_PURGE_DELAY", "-1h")
	if _, err := Load(); err == nil {
		t.Fatal("expected errors")
	}
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "pk")
	t.Setenv("MEMBERSHIP_TERM_START_MONTH", "9")
	t.Setenv("MEMBER_PURGE_DELAY", "1h")
	t.Setenv("GOOGLE_SA_JSON_FILE", "/sa.json")
	t.Setenv("GOOGLE_ADMIN_SUBJECT", "admin@x.fr")
	t.Setenv("KEYCLOAK_URL", "http://kc")
	t.Setenv("KEYCLOAK_CLIENT_ID", "members")
	t.Setenv("KEYCLOAK_CLIENT_SECRET", "s")
	c, err := Load()
	if err != nil || !c.Google.Enabled() || !c.Keycloak.Enabled() {
		t.Fatalf("production: %v", err)
	}
}
