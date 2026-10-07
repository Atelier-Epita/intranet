package config

import (
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "k")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != ":8085" || c.MetricsAddr != ":9185" || c.PublicURL != "https://atelier-maker.fr" ||
		c.PurgeDelay != 24*time.Hour || c.CustodyTopic != "borrowing.sheet.v1" || len(c.Sites) != 2 {
		t.Fatalf("%+v", c)
	}
	t.Setenv("HTTP_ADDR", ":9999")
	t.Setenv("INVENTORY_PURGE_DELAY", "-1h")
	t.Setenv("INVENTORY_PURGE_INTERVAL", "0s")
	c, err = Load()
	if err == nil || c.HTTPAddr != ":9999" {
		t.Fatalf("%+v %v", c, err)
	}
}

func TestRequired(t *testing.T) {
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "")
	if _, err := Load(); err == nil {
		t.Fatal("missing key accepted")
	}
}
