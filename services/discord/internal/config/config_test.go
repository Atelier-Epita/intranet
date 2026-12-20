package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Setenv("APP_ENV", "test")
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "pub")
	t.Setenv("PRINCIPAL_SIGNING_KEY", "priv")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != ":8098" || c.MetricsAddr != ":9198" || c.Enabled() || c.SyncWindow != 360*time.Hour ||
		c.ReconcileInterval != 15*time.Minute || c.MongoDatabase != "discord" {
		t.Fatalf("defaults %+v", c)
	}
	t.Setenv("DISCORD_BOT_TOKEN", "tok")
	_, err = Load()
	for _, want := range []string{"DISCORD_APPLICATION_ID", "DISCORD_REDIRECT_URL"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("want %s error, got %v", want, err)
		}
	}
	t.Setenv("DISCORD_APPLICATION_ID", "42")
	t.Setenv("DISCORD_CLIENT_SECRET", "sec")
	t.Setenv("DISCORD_REDIRECT_URL", "https://intranet.test/app/profile/discord/callback")
	if c, err = Load(); err != nil || !c.Enabled() {
		t.Fatalf("enabled: %v", err)
	}
	t.Setenv("DISCORD_SYNC_WINDOW", "2000h")
	t.Setenv("DISCORD_RECONCILE_INTERVAL", "0s")
	t.Setenv("PUBLIC_WEB_URL", "nope")
	_, err = Load()
	for _, want := range []string{"DISCORD_SYNC_WINDOW", "DISCORD_RECONCILE_INTERVAL", "PUBLIC_WEB_URL"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("want %s error, got %v", want, err)
		}
	}
}
