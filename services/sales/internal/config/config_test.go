package config

import (
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "pk")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != ":8095" || c.MetricsAddr != ":9195" || c.MongoDatabase != "sales" ||
		c.PurgeDelay != 30*24*time.Hour || c.PurgeInterval != time.Hour || c.AuthzURL == "" ||
		c.FinanceURL != "http://localhost:8091" || c.ProjectsURL != "http://localhost:8088" || c.InventoryURL != "http://localhost:8085" || c.PublicURL == "" || c.Timezone.String() != "Europe/Paris" {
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
		t.Fatal("missing key accepted")
	}
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "pk")
	t.Setenv("SALES_PURGE_INTERVAL", "0s")
	if _, err := Load(); err == nil {
		t.Fatal("zero interval accepted")
	}
	t.Setenv("SALES_PURGE_INTERVAL", "1h")
	t.Setenv("SALES_TIMEZONE", "Mars/Olympus")
	if _, err := Load(); err == nil {
		t.Fatal("unknown time zone accepted")
	}
}
