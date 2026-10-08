package config

import (
	"testing"
	"time"
)

func base(t *testing.T) {
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "pub")
	t.Setenv("PRINCIPAL_SIGNING_KEY", "sign")
	t.Setenv("CRYPTO_KEK", "kek")
	t.Setenv("APP_ENV", "development")
}

func TestLoad(t *testing.T) {
	base(t)
	t.Setenv("ALERT_EMAIL", "ops@x.test, Team <team@x.test>")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != ":8089" || c.MetricsAddr != ":9189" || c.MongoDatabase != "notifications" || len(c.AlertEmails) != 2 ||
		c.Delivery.MaxAttempts != 8 || c.SMTP.Port != 587 || c.TrainingNotice != 30*24*time.Hour {
		t.Fatalf("defaults: %+v", c)
	}
}

func TestLoadInvalid(t *testing.T) {
	cases := map[string]string{
		"ALERT_EMAIL":           "not an address",
		"DELIVERY_MAX_ATTEMPTS": "0",
		"SMTP_PORT":             "70000",
		"SMTP_FROM":             "nope",
		"WEBHOOK_TIMEOUT":       "-1s",
	}
	for k, v := range cases {
		t.Run(k, func(t *testing.T) {
			base(t)
			t.Setenv(k, v)
			if _, err := Load(); err == nil {
				t.Fatalf("%s=%s accepted", k, v)
			}
		})
	}
	t.Run("production", func(t *testing.T) {
		base(t)
		t.Setenv("APP_ENV", "production")
		t.Setenv("WEBHOOK_ALLOW_PRIVATE", "true")
		if _, err := Load(); err == nil {
			t.Fatal("production without alert token accepted")
		}
	})
}
