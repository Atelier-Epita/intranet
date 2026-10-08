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
	if c.HTTPAddr != ":8093" || c.MetricsAddr != ":9193" || c.MongoDatabase != "search" || c.IndexName != "atelier-search" ||
		c.ReindexInterval != 30*time.Second || c.Upstreams.Finance == "" || c.OpenSearchURL[0] != "http://localhost:9200" {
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
	t.Setenv("REINDEX_CHECK_INTERVAL", "0s")
	if _, err := Load(); err == nil {
		t.Fatal("zero interval accepted")
	}
}
