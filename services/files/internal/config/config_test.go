package config

import (
	"testing"
	"time"
)

func setRequired(t *testing.T) {
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "k")
	t.Setenv("S3_ENDPOINT", "http://localhost:3900")
	t.Setenv("S3_ACCESS_KEY", "a")
	t.Setenv("S3_SECRET_KEY", "s")
	t.Setenv("APP_ENV", "test")
}

func TestLoadDefaults(t *testing.T) {
	setRequired(t)
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != ":8084" || c.MetricsAddr != ":9184" || c.Bucket != "atelier-files" || c.MaxBytes != 20<<20 ||
		c.MaxImageDimension != 2560 || c.ThumbDimension != 320 || c.URLTTL != 5*time.Minute ||
		c.PurgeDelay != 24*time.Hour || c.S3.PublicEndpoint != "http://localhost:3900" || c.MongoDatabase != "files" ||
		len(c.Delegates) != 0 || c.DelegateTimeout != 3*time.Second {
		t.Fatalf("defaults: %+v", c)
	}
}

func TestLoadOverridesAndErrors(t *testing.T) {
	setRequired(t)
	t.Setenv("HTTP_ADDR", ":1")
	t.Setenv("METRICS_ADDR", ":2")
	t.Setenv("FILES_URL_TTL", "1m")
	c, err := Load()
	if err != nil || c.HTTPAddr != ":1" || c.MetricsAddr != ":2" || c.URLTTL != time.Minute {
		t.Fatalf("overrides: %v %+v", err, c)
	}
	for key, value := range map[string]string{
		"FILES_MAX_BYTES": "0", "FILES_THUMB_DIMENSION": "5000", "FILES_MAX_PIXELS": "0",
		"FILES_URL_TTL": "200h", "FILES_PURGE_DELAY": "-1h", "FILES_CONVERT_WORKERS": "x",
		"FILES_DELEGATES": "borrowing", "FILES_DELEGATE_TIMEOUT": "0s",
	} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, value)
			if _, err := Load(); err == nil {
				t.Fatalf("%s=%s accepted", key, value)
			}
		})
	}
	t.Setenv("S3_ENDPOINT", "")
	if _, err := Load(); err == nil {
		t.Fatal("S3_ENDPOINT is required")
	}
}

func TestParseDelegates(t *testing.T) {
	d, err := ParseDelegates(" borrowing=http://b:8087/ , inventory=https://i , ")
	if err != nil || len(d) != 2 || d["borrowing"] != "http://b:8087" || d["inventory"] != "https://i" {
		t.Fatalf("delegates: %v %v", d, err)
	}
	for _, bad := range []string{"x", "Bad=http://a", "files=http://a", "a=ftp://a", "a=http://", "a=http://x,a=http://y"} {
		if _, err := ParseDelegates(bad); err == nil {
			t.Fatalf("%q accepted", bad)
		}
	}
}
