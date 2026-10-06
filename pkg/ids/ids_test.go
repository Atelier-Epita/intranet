package ids

import (
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	a, b := NewAt(time.Unix(1, 0)), New()
	if !Valid(a) || !Valid(b) || a >= b {
		t.Fatalf("invalid or unsorted ids %s %s", a, b)
	}
	if Valid("nope") {
		t.Fatal("accepted invalid id")
	}
}

func TestMonotonic(t *testing.T) {
	prev := New()
	for range 1000 {
		next := New()
		if next <= prev {
			t.Fatalf("not monotonic: %s <= %s", next, prev)
		}
		prev = next
	}
}
