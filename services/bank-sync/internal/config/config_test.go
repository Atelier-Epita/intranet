package config

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"strings"
	"testing"
	"time"
)

func base(t *testing.T) {
	t.Helper()
	t.Setenv("APP_ENV", "development")
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "pk")
	t.Setenv("CRYPTO_KEK", "kek")
}

func TestLoadDefaults(t *testing.T) {
	base(t)
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != ":8092" || c.MetricsAddr != ":9192" || c.MongoDatabase != "bank" || c.SyncInterval != 6*time.Hour ||
		len(c.Providers) != 1 || c.Providers[0] != "mock" || c.Bank.ExpiringNotice != 7*day || c.Bank.Overlap != 3*day {
		t.Fatalf("defaults %+v", c)
	}
	t.Setenv("MONGO_DATABASE", "bank_e2e")
	if c, _ := Load(); c.MongoDatabase != "bank_e2e" {
		t.Fatalf("database %q", c.MongoDatabase)
	}
}

func TestLoadErrors(t *testing.T) {
	cases := map[string]string{
		"BANK_SYNC_INTERVAL":     "0s",
		"BANK_CONSENT_DURATION":  "5000h",
		"BANK_PROVIDERS":         "mock,qonto",
		"ENABLEBANKING_PSU_TYPE": "robot",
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
	t.Run("enablebanking without key", func(t *testing.T) {
		base(t)
		t.Setenv("BANK_PROVIDERS", "enablebanking")
		if _, err := Load(); err == nil {
			t.Fatal("missing key accepted")
		}
	})
	t.Run("mock provider in production", func(t *testing.T) {
		base(t)
		t.Setenv("APP_ENV", "production")
		const refused = "mock provider"
		if _, err := Load(); err == nil || !strings.Contains(err.Error(), refused) {
			t.Fatalf("default provider: %v", err)
		}
		t.Setenv("BANK_PROVIDERS", "wise,mock")
		if _, err := Load(); err == nil || !strings.Contains(err.Error(), refused) {
			t.Fatalf("mock next to a real provider: %v", err)
		}
		t.Setenv("BANK_PROVIDERS", "wise")
		if _, err := Load(); err != nil && strings.Contains(err.Error(), refused) {
			t.Fatalf("wise only: %v", err)
		}
	})
	t.Run("missing secrets", func(t *testing.T) {
		t.Setenv("APP_ENV", "development")
		if _, err := Load(); err == nil {
			t.Fatal("missing keys accepted")
		}
	})
}

func TestRegistry(t *testing.T) {
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	pemKey := base64.StdEncoding.EncodeToString(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)}))
	base(t)
	t.Setenv("BANK_PROVIDERS", "mock,wise,enablebanking")
	t.Setenv("ENABLEBANKING_APP_ID", "app")
	t.Setenv("ENABLEBANKING_PRIVATE_KEY", pemKey)
	t.Setenv("WISE_SCA_PRIVATE_KEY", pemKey)
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	r, err := c.Registry()
	if err != nil || len(r.Names()) != 3 {
		t.Fatalf("registry %v %v", r.Names(), err)
	}
	c.WiseSCAKey = "bad"
	if _, err := c.Registry(); err == nil {
		t.Fatal("bad wise key")
	}
	c.WiseSCAKey, c.EnableBankingKey = "", "bad"
	if _, err := c.Registry(); err == nil {
		t.Fatal("bad enablebanking key")
	}
	c.Providers = []string{"wise"}
	if r, err := c.Registry(); err != nil || len(r.Names()) != 1 {
		t.Fatal("wise without SCA key")
	}
}
