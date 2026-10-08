package store

import (
	"context"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

func TestJobs(t *testing.T) {
	client, db := mongotest.Start(t)
	s := New(client, db)
	now := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	ctx := principal.WithContext(context.Background(), principal.Principal{ID: "u1", Kind: principal.KindUser})

	if j, err := s.Get(ctx); err != nil || j.Status != StatusIdle {
		t.Fatalf("idle: %+v %v", j, err)
	}
	if ok, err := s.Start(ctx); ok || err != nil {
		t.Fatal("nothing to start")
	}
	j, err := s.Request(ctx)
	if err != nil || j.Status != StatusPending || j.RequestedAt == nil {
		t.Fatalf("request: %+v %v", j, err)
	}
	if n, _ := db.Collection(outbox.Collection).CountDocuments(ctx, bson.D{}); n != 1 {
		t.Fatalf("audit record: %d", n)
	}
	if ok, err := s.Start(ctx); !ok || err != nil {
		t.Fatal("start")
	}
	if ok, _ := s.Start(ctx); ok {
		t.Fatal("running job started twice")
	}
	if err := s.Finish(ctx, 12, []string{"quote"}); err != nil {
		t.Fatal(err)
	}
	if j, _ := s.Get(ctx); j.Status != StatusFailed || j.Indexed != 12 || len(j.FailedTypes) != 1 {
		t.Fatalf("finished: %+v", j)
	}
	// A request during a run keeps the job pending after the run.
	_, _ = s.Request(ctx)
	_, _ = s.Start(ctx)
	_, _ = s.Request(ctx)
	_ = s.Finish(ctx, 1, nil)
	if j, _ := s.Get(ctx); j.Status != StatusPending {
		t.Fatalf("request during run lost: %+v", j)
	}
	// A crashed run is restarted after an hour.
	_, _ = s.Start(ctx)
	if ok, _ := s.Start(ctx); ok {
		t.Fatal("fresh run restarted")
	}
	now = now.Add(2 * time.Hour)
	if ok, _ := s.Start(ctx); !ok {
		t.Fatal("stale run not restarted")
	}
	_ = s.Finish(ctx, 3, nil)
	if j, _ := s.Get(ctx); j.Status != StatusDone {
		t.Fatalf("done: %+v", j)
	}

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.Request(cancelled); err == nil {
		t.Fatal("request error expected")
	}
	if _, err := s.Get(cancelled); err == nil {
		t.Fatal("get error expected")
	}
	if _, err := s.Start(cancelled); err == nil {
		t.Fatal("start error expected")
	}
	if err := s.Finish(cancelled, 0, nil); err == nil {
		t.Fatal("finish error expected")
	}
}
