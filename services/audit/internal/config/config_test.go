package config

import "testing"

func TestLoad(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	if _, err := Load(); err == nil {
		t.Fatal("missing required vars must fail")
	}
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "k")
	t.Setenv("IMMUDB_PASSWORD", "p")
	t.Setenv("KAFKA_BROKERS", "a:1,b:2")
	c, err := Load()
	if err != nil || len(c.KafkaBrokers) != 2 || c.ImmudbPort != 3322 || c.Service != "audit" {
		t.Fatalf("load: %+v %v", c, err)
	}
}
