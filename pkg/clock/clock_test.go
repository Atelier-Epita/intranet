package clock

import (
	"testing"
	"time"
)

func TestNow(t *testing.T) {
	var system Func
	if got := system.Now(); got.Location() != time.UTC || time.Since(got) > time.Minute {
		t.Fatalf("system clock %v", got)
	}
	fixed := time.Date(2026, 10, 7, 12, 0, 0, 0, time.FixedZone("CEST", 7200))
	if got := Func(func() time.Time { return fixed }).Now(); got.Location() != time.UTC || !got.Equal(fixed) {
		t.Fatalf("injected clock %v", got)
	}
}
