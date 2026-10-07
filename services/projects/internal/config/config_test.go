package config

import (
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "pk")
	t.Setenv("PRINCIPAL_SIGNING_KEY", "sk")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != ":8088" || c.MetricsAddr != ":9188" || c.MongoDatabase != "projects" ||
		c.ProvisionInterval != 30*time.Second || c.PurgeDelay != 30*24*time.Hour || c.InventoryURL == "" {
		t.Fatalf("defaults: %+v", c)
	}
	t.Setenv("HTTP_ADDR", ":9000")
	t.Setenv("METRICS_ADDR", ":9001")
	if c, _ := Load(); c.HTTPAddr != ":9000" || c.MetricsAddr != ":9001" {
		t.Fatal("address overrides")
	}
}

func TestLoadErrors(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	if _, err := Load(); err == nil {
		t.Fatal("missing keys accepted")
	}
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "pk")
	t.Setenv("PRINCIPAL_SIGNING_KEY", "sk")
	t.Setenv("PROJECTS_PROVISION_INTERVAL", "0s")
	if _, err := Load(); err == nil {
		t.Fatal("zero interval accepted")
	}
}
