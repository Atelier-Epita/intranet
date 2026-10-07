package config

import (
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
