package jobs

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
)

type syncer struct {
	actor string
	age   time.Duration
	limit int
}

func (s *syncer) SyncStale(ctx context.Context, age time.Duration, limit int) error {
	s.actor, s.age, s.limit = principal.FromContext(ctx).ID, age, limit
	return nil
}

func TestReconcile(t *testing.T) {
	s := &syncer{}
	if err := Reconcile(s, time.Minute)(context.Background()); err != nil {
		t.Fatal(err)
	}
	if s.actor != "signatures" || s.age != time.Minute || s.limit != BatchSize {
		t.Fatalf("%+v", s)
	}
}
