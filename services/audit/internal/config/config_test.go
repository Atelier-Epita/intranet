package config

import (
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	if _, err := Load(); err == nil {
		t.Fatal("missing required vars must fail")
	}
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "k")
	t.Setenv("IMMUDB_PASSWORD", "p")
	t.Setenv("KAFKA_BROKERS", "a:1,b:2")
	c, err := Load()
	if err != nil || len(c.Kafka.Brokers) != 2 || c.ImmudbPort != 3322 || c.Service != "audit" {
		t.Fatalf("load: %+v %v", c, err)
	}
	if c.IPRetention != 365*24*time.Hour || c.MongoDatabase != "audit" {
		t.Fatalf("defaults: %+v", c)
	}
	t.Setenv("AUDIT_IP_RETENTION", "-1h")
	if _, err := Load(); err == nil {
		t.Fatal("negative retention accepted")
	}
}
