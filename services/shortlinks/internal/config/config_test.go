package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Setenv("APP_ENV", "test")
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "pub")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != ":8099" || c.MetricsAddr != ":9199" || c.MongoDatabase != "shortlinks" ||
		c.TTL != 180*24*time.Hour || c.MinLength != 6 || c.PublicWebURL != "http://localhost:3000" {
		t.Fatalf("defaults %+v", c)
	}
	t.Setenv("PUBLIC_WEB_URL", "ftp://x")
	t.Setenv("SHORTLINKS_TTL", "1m")
	t.Setenv("SHORTLINKS_MIN_LENGTH", "23")
	_, err = Load()
	for _, want := range []string{"PUBLIC_WEB_URL", "SHORTLINKS_TTL", "SHORTLINKS_MIN_LENGTH"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("want %s error, got %v", want, err)
		}
	}
}
