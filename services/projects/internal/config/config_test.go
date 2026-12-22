package config

import (
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	if _, err := Load(); err == nil {
		t.Fatal("missing keys accepted")
	}
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "pk")
	t.Setenv("PRINCIPAL_SIGNING_KEY", "sk")
	c, err := Load()
	if err != nil || c.HTTPAddr != ":8088" || c.MetricsAddr != ":9188" || c.MongoDatabase != "projects" ||
		c.ProvisionInterval != 30*time.Second || c.PurgeDelay != 30*24*time.Hour || c.InventoryURL == "" {
		t.Fatalf("defaults: %+v %v", c, err)
	}
	t.Setenv("PROJECTS_PROVISION_INTERVAL", "0s")
	if _, err := Load(); err == nil {
		t.Fatal("zero interval accepted")
	}
}
