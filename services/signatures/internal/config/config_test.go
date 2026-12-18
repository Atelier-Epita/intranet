package config

import (
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Setenv("APP_ENV", "test")
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "pub")
	t.Setenv("PRINCIPAL_SIGNING_KEY", "priv")
	t.Setenv("DOCUMENSO_API_TOKEN", "api_x")
	t.Setenv("DOCUMENSO_WEBHOOK_SECRET", strings.Repeat("s", 32))
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != ":8097" || c.MetricsAddr != ":9197" || !c.DeleteAfterArchive || c.MongoDatabase != "signatures" {
		t.Fatalf("defaults %+v", c)
	}
	t.Setenv("DOCUMENSO_URL", "ftp://x")
	t.Setenv("DOCUMENSO_WEBHOOK_SECRET", "short")
	t.Setenv("SIGNATURES_MAX_DOCUMENT_BYTES", "0")
	t.Setenv("SIGNATURES_SYNC_INTERVAL", "0s")
	_, err = Load()
	for _, want := range []string{"DOCUMENSO_URL", "DOCUMENSO_WEBHOOK_SECRET", "SIGNATURES_MAX_DOCUMENT_BYTES", "SIGNATURES_SYNC_INTERVAL"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("want %s error, got %v", want, err)
		}
	}
}
