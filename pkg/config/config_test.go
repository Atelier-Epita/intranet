package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoader(t *testing.T) {
	t.Setenv("A_STR", " hello ")
	t.Setenv("A_INT", "42")
	t.Setenv("A_BAD_INT", "x")
	t.Setenv("A_BOOL", "true")
	t.Setenv("A_DUR", "2s")
	t.Setenv("A_LIST", "a, b,,c")

	var l Loader
	if got := l.String("A_STR", "d"); got != "hello" {
		t.Errorf("String = %q", got)
	}
	if got := l.String("MISSING", "d"); got != "d" {
		t.Errorf("String default = %q", got)
	}
	if got := l.Int("A_INT", 0); got != 42 {
		t.Errorf("Int = %d", got)
	}
	if got := l.Bool("A_BOOL", false); !got {
		t.Error("Bool = false")
	}
	if got := l.Duration("A_DUR", 0); got != 2*time.Second {
		t.Errorf("Duration = %v", got)
	}
	if got := l.List("A_LIST", nil); len(got) != 3 || got[2] != "c" {
		t.Errorf("List = %v", got)
	}
	if l.Err() != nil {
		t.Fatalf("unexpected error: %v", l.Err())
	}
	l.Int("A_BAD_INT", 1)
	l.Require("MISSING")
	if l.Err() == nil {
		t.Fatal("expected errors")
	}
}

func TestLoaderDefaultsAndParseErrors(t *testing.T) {
	t.Setenv("BAD_BOOL", "maybe")
	t.Setenv("BAD_DUR", "soon")
	var l Loader
	if got := l.Int("MISSING", 7); got != 7 {
		t.Errorf("Int default = %d", got)
	}
	if got := l.Bool("MISSING", true); !got {
		t.Error("Bool default = false")
	}
	if got := l.Duration("MISSING", time.Minute); got != time.Minute {
		t.Errorf("Duration default = %v", got)
	}
	if got := l.List("MISSING", []string{"d"}); len(got) != 1 || got[0] != "d" {
		t.Errorf("List default = %v", got)
	}
	if l.Err() != nil {
		t.Fatalf("defaults recorded errors: %v", l.Err())
	}
	if got := l.Bool("BAD_BOOL", true); !got {
		t.Error("Bool on parse error must return the default")
	}
	if got := l.Duration("BAD_DUR", time.Second); got != time.Second {
		t.Errorf("Duration on parse error = %v", got)
	}
	err := l.Err()
	if err == nil || !strings.Contains(err.Error(), "BAD_BOOL") || !strings.Contains(err.Error(), "BAD_DUR") {
		t.Fatalf("Err() = %v, want both keys", err)
	}
}

func TestLoadCommon(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	var l Loader
	c := LoadCommon(&l, "svc")
	if c.IsProduction() || c.HTTPAddr != ":8080" || l.Err() != nil {
		t.Fatalf("unexpected %+v %v", c, l.Err())
	}
	t.Setenv("APP_ENV", "bogus")
	var l2 Loader
	LoadCommon(&l2, "svc")
	if l2.Err() == nil {
		t.Fatal("expected env error")
	}
}

func TestLoadBackend(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "pk")
	t.Setenv("METRICS_ADDR", ":9001")
	t.Setenv("KAFKA_BROKERS", "a:1,b:2")
	var l Loader
	c := LoadBackend(&l, "svc", ":8088", ":9188")
	if l.Err() != nil || c.Service != "svc" || c.HTTPAddr != ":8088" || c.MetricsAddr != ":9001" || c.MongoDatabase != "svc" ||
		c.PrincipalKey != "pk" || len(c.Kafka.Brokers) != 2 || c.AuthzURL != "http://localhost:8081" {
		t.Fatalf("unexpected %+v %v", c, l.Err())
	}
	t.Setenv("PRINCIPAL_PUBLIC_KEY", "")
	if LoadBackend(&l, "svc", ":8088", ":9188"); l.Err() == nil {
		t.Fatal("missing principal key accepted")
	}
}
