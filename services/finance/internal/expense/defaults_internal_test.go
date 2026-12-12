package expense

import (
	"errors"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// TestServiceDefaults covers the fallbacks of a zero-value service and the error mapping.
func TestServiceDefaults(t *testing.T) {
	s := &Service{}
	if d := time.Since(s.now()); d < 0 || d > time.Minute {
		t.Fatalf("now %v", d)
	}
	if len(s.today()) != 10 {
		t.Fatal("today")
	}
	if p := problem.From(unavailable(store.ErrConflict)); p.Status != 409 {
		t.Fatalf("conflict %d", p.Status)
	}
	if p := problem.From(unavailable(errors.New("boom"))); p.Status != 503 {
		t.Fatalf("unavailable %d", p.Status)
	}
	if p := problem.From(unavailable(problem.Forbidden("x"))); p.Status != 403 {
		t.Fatalf("passthrough %d", p.Status)
	}
}
