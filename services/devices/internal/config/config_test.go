package config

import (
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "pk")
	t.Setenv("PRINCIPAL_SIGNING_KEY", "sk")
	t.Setenv("CRYPTO_KEK", "k")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != ":8094" || c.MetricsAddr != ":9194" || c.MongoDatabase != "devices" ||
		c.OfflineAfter != 2*time.Minute || c.MaxAttempts != 5 || c.InventoryURL == "" {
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
	t.Setenv("CRYPTO_KEK", "k")
	t.Setenv("DEVICES_OFFLINE_AFTER", "0s")
	if _, err := Load(); err == nil {
		t.Fatal("zero duration accepted")
	}
	t.Setenv("DEVICES_OFFLINE_AFTER", "1m")
	t.Setenv("DEVICES_JOB_MAX_ATTEMPTS", "0")
	if _, err := Load(); err == nil {
		t.Fatal("zero attempts accepted")
	}
}
