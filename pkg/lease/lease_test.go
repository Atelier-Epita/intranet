package lease

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
)

func TestLease(t *testing.T) {
	_, db := mongotest.Start(t)
	ctx := context.Background()
	a, b := New(db, "job", time.Minute), New(db, "job", time.Minute)
	if ok, err := a.Acquire(ctx); !ok || err != nil {
		t.Fatalf("a: %v %v", ok, err)
	}
	if ok, err := b.Acquire(ctx); ok || err != nil {
		t.Fatalf("b must not acquire: %v %v", ok, err)
	}
	if ok, _ := a.Acquire(ctx); !ok {
		t.Fatal("renew failed")
	}
	if err := a.Release(ctx); err != nil {
		t.Fatal(err)
	}
	if ok, _ := b.Acquire(ctx); !ok {
		t.Fatal("b must acquire after release")
	}

	c := New(db, "loop", time.Minute)
	var runs atomic.Int32
	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		RunEvery(runCtx, c, 10*time.Millisecond, slog.New(slog.NewTextHandler(io.Discard, nil)), func(context.Context) error {
			runs.Add(1)
			return errors.New("logged, not fatal")
		})
		close(done)
	}()
	for runs.Load() < 3 {
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	<-done
	if ok, _ := New(db, "loop", time.Minute).Acquire(ctx); !ok {
		t.Fatal("lease not released on stop")
	}
}

func TestEvery(t *testing.T) {
	_, db := mongotest.Start(t)
	ctx, cancel := context.WithCancel(context.Background())
	var logs bytes.Buffer
	runs := 0
	Every(ctx, db, "count", 10*time.Millisecond, slog.New(slog.NewTextHandler(&logs, nil)), "things purged", func(context.Context) (int, error) {
		if runs++; runs == 2 {
			cancel()
		}
		return 3 * (runs % 2), nil
	})
	if runs != 2 || strings.Count(logs.String(), "things purged") != 1 || !strings.Contains(logs.String(), "count=3") {
		t.Fatalf("%d runs: %s", runs, logs.String())
	}
}
