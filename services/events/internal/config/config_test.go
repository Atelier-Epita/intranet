package config

import (
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "pk")
	t.Setenv("PRINCIPAL_SIGNING_KEY", "sk")
	t.Setenv("EVENTS_PUBLIC_URL", "https://api.example.org/")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != ":8086" || c.MetricsAddr != ":9186" || c.MongoDatabase != "events" ||
		c.DefaultTimezone != "Europe/Paris" || c.PublicURL != "https://api.example.org" || c.Google.Enabled() ||
		c.PurgeDelay != 30*24*time.Hour || c.Host != "api.example.org" {
		t.Fatalf("defaults: %+v", c)
	}
}

func TestLoadErrors(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("DEFAULT_TIMEZONE", "Mars/Olympus")
	t.Setenv("EVENTS_PUBLIC_URL", "not a url")
	t.Setenv("EVENT_PURGE_INTERVAL", "0s")
	if _, err := Load(); err == nil {
		t.Fatal("expected errors")
	}
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "pk")
	t.Setenv("PRINCIPAL_SIGNING_KEY", "sk")
	t.Setenv("DEFAULT_TIMEZONE", "UTC")
	t.Setenv("EVENTS_PUBLIC_URL", "https://api.example.org")
	t.Setenv("EVENT_PURGE_INTERVAL", "1h")
	t.Setenv("GOOGLE_SA_JSON_FILE", "/sa.json")
	t.Setenv("GOOGLE_CALENDAR_ID", "cal@group.calendar.google.com")
	c, err := Load()
	if err != nil || !c.Google.Enabled() {
		t.Fatalf("production: %v", err)
	}
}
