package api

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCoalesced(t *testing.T) {
	h := &Handler{Log: nil}
	var wg sync.WaitGroup
	h.Background = func(ctx context.Context, fn func(context.Context) error) {
		wg.Add(1)
		go func() { defer wg.Done(); _ = fn(ctx) }()
	}
	release := make(chan struct{})
	started := make(chan struct{}, 10)
	var runs, concurrent, peak atomic.Int32
	job := func(context.Context) error {
		n := concurrent.Add(1)
		for p := peak.Load(); n > p && !peak.CompareAndSwap(p, n); p = peak.Load() {
		}
		runs.Add(1)
		started <- struct{}{}
		<-release
		concurrent.Add(-1)
		return nil
	}
	ctx := context.Background()
	h.coalesced(ctx, "g1", "test", job)
	<-started // first run in progress
	for range 20 {
		h.coalesced(ctx, "g1", "test", job) // one pending, the rest dropped
	}
	h.coalesced(ctx, "g2", "test", job) // other key: independent
	<-started
	close(release)
	wg.Wait()
	if runs.Load() != 3 {
		t.Fatalf("runs %d, want 3 (g1 running + g1 pending + g2)", runs.Load())
	}
	if peak.Load() > 2 {
		t.Fatalf("peak %d", peak.Load())
	}
	// Idle again: a new request runs.
	h.coalesced(ctx, "g1", "test", func(context.Context) error { runs.Add(1); return nil })
	wg.Wait()
	if runs.Load() != 4 {
		t.Fatalf("runs %d", runs.Load())
	}
	if len(h.jobs.running) != 0 || len(h.jobs.pending) != 0 {
		t.Fatalf("state not cleaned %v %v", h.jobs.running, h.jobs.pending)
	}
}

func TestCoalescedSerialisesAKey(t *testing.T) {
	h := &Handler{}
	var wg sync.WaitGroup
	h.Background = func(ctx context.Context, fn func(context.Context) error) {
		wg.Add(1)
		go func() { defer wg.Done(); _ = fn(ctx) }()
	}
	var concurrent, peak atomic.Int32
	for range 50 {
		h.coalesced(context.Background(), "g", "test", func(context.Context) error {
			if n := concurrent.Add(1); n > peak.Load() {
				peak.Store(n)
			}
			time.Sleep(time.Millisecond)
			concurrent.Add(-1)
			return nil
		})
	}
	wg.Wait()
	if peak.Load() != 1 {
		t.Fatalf("a key must run one job at a time, peak %d", peak.Load())
	}
}
