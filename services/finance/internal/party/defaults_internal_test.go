package party

import (
	"errors"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// TestServiceDefaults covers the fallbacks of a zero-value service and the error mapping.
func TestServiceDefaults(t *testing.T) {
	s := &Service{}
	if d := time.Since(s.now()); d < 0 || d > time.Minute {
		t.Fatalf("now %v", d)
	}

	if p := problem.From(unavailable(errors.New("boom"))); p.Status != 503 {
		t.Fatalf("unavailable %d", p.Status)
	}

}
