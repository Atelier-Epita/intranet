package config

import (
	"encoding/base64"
	"strings"
	"testing"
)

func setBase(t *testing.T) {
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "Y4UZIWZQa9/4q4wnuiWStDqLvrpaKIr8hZPgNyzq2uE=")
	t.Setenv("APP_ENV", "development")
	t.Setenv("S3_ENDPOINT", "http://localhost:3900")
	t.Setenv("S3_ACCESS_KEY", "k")
	t.Setenv("S3_SECRET_KEY", "s")
	t.Setenv("CRYPTO_KEK", base64.StdEncoding.EncodeToString(make([]byte, 32)))
}

func TestLoadDefaults(t *testing.T) {
	setBase(t)
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != ":8087" || c.MetricsAddr != ":9187" || c.IdentityBucket != "atelier-identity" {
		t.Fatalf("defaults %+v", c)
	}
	if len(c.SearchKey) != 32 || c.PhotoRetention.Hours() != 24 || c.ArchiveRetention.Hours() != 43800 {
		t.Fatalf("derived %+v", c)
	}
}

func TestLoadErrors(t *testing.T) {
	cases := map[string]map[string]string{
		"BORROWING_SEARCH_KEY":         {"BORROWING_SEARCH_KEY": "short"},
		"BORROWING_MAX_PHOTO_BYTES":    {"BORROWING_MAX_PHOTO_BYTES": "0"},
		"BORROWING_ARCHIVE_RETENTION":  {"BORROWING_ARCHIVE_RETENTION": "1h"},
		"BORROWING_DRAFT_RETENTION":    {"BORROWING_DRAFT_RETENTION": "0s"},
		"BORROWING_JOB_INTERVAL":       {"BORROWING_JOB_INTERVAL": "0s"},
		"PRINCIPAL_SIGNING_KEY":        {"APP_ENV": "production"},
		"required with a Barbican KEK": {"CRYPTO_KEK": ""},
	}
	for want, env := range cases {
		t.Run(want, func(t *testing.T) {
			setBase(t)
			for k, v := range env {
				t.Setenv(k, v)
			}
			if _, err := Load(); err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("err %v", err)
			}
		})
	}
}

func TestSearchKeyExplicit(t *testing.T) {
	setBase(t)
	key := make([]byte, 32)
	key[0] = 7
	t.Setenv("BORROWING_SEARCH_KEY", base64.StdEncoding.EncodeToString(key))
	t.Setenv("HTTP_ADDR", ":9999")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.SearchKey[0] != 7 {
		t.Fatal("explicit key ignored")
	}
}
