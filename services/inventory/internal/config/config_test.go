package config

import (
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "")
	if _, err := Load(); err == nil {
		t.Fatal("missing key accepted")
	}
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "k")
	c, err := Load()
	if err != nil || c.HTTPAddr != ":8085" || c.MetricsAddr != ":9185" || c.MongoDatabase != "inventory" ||
		c.PublicURL != "https://atelier-maker.fr" || c.PurgeDelay != 24*time.Hour || c.CustodyTopic != "borrowing.sheet.v1" ||
		c.PurchaseTopic != "finance.purchase.v1" || len(c.Sites) != 2 {
		t.Fatalf("defaults: %+v %v", c, err)
	}
	for key, bad := range map[string]string{"INVENTORY_PURGE_DELAY": "-1h", "INVENTORY_PURGE_INTERVAL": "0s"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, bad)
			if _, err := Load(); err == nil {
				t.Fatal("accepted")
			}
		})
	}
}
