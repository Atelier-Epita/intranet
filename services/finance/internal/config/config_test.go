package config

import (
	"encoding/base64"
	"strings"
	"testing"
)

func setBase(t *testing.T) {
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "Y4UZIWZQa9/4q4wnuiWStDqLvrpaKIr8hZPgNyzq2uE=")
	t.Setenv("PRINCIPAL_SIGNING_KEY", "ZGV2LW9ubHktZWQyNTUxOS1zZWVkLTMyLWJ5dGVzISE=")
	t.Setenv("APP_ENV", "development")
	t.Setenv("CRYPTO_KEK", base64.StdEncoding.EncodeToString(make([]byte, 32)))
}

func TestLoadDefaults(t *testing.T) {
	setBase(t)
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != ":8091" || c.MetricsAddr != ":9191" || c.BankTopic != "bank.transaction.v1" {
		t.Fatalf("defaults %+v", c)
	}
	if len(c.SearchKey) != 32 || c.Timezone.String() != "Europe/Paris" {
		t.Fatalf("derived %+v", c)
	}
}

func TestLoadExplicitKey(t *testing.T) {
	setBase(t)
	t.Setenv("FINANCE_SEARCH_KEY", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	c, err := Load()
	if err != nil || len(c.SearchKey) != 32 {
		t.Fatal(err)
	}
}

func TestLoadErrors(t *testing.T) {
	cases := map[string]map[string]string{
		"FINANCE_SEARCH_KEY":           {"FINANCE_SEARCH_KEY": "short"},
		"FINANCE_JOB_INTERVAL":         {"FINANCE_JOB_INTERVAL": "0s"},
		"FINANCE_RETENTION_YEARS":      {"FINANCE_RETENTION_YEARS": "0"},
		"go together":                  {"EINVOICING_CLIENT_ID": "id"},
		"unknown time zone":            {"FINANCE_TIMEZONE": "Nowhere/Land"},
		"required with a Barbican KEK": {"CRYPTO_KEK": ""},
	}
	for want, env := range cases {
		t.Run(want, func(t *testing.T) {
			setBase(t)
			for k, v := range env {
				t.Setenv(k, v)
			}
			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("err %v, want %q", err, want)
			}
		})
	}
}
