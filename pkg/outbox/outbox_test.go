package outbox

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
)

type memPub struct {
	mu   sync.Mutex
	msgs []Message
	fail bool
}

func (p *memPub) Publish(_ context.Context, msgs []Message) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.fail {
		return errors.New("kafka down")
	}
	p.msgs = append(p.msgs, msgs...)
	return nil
}

func (p *memPub) count() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.msgs)
}

func TestTopicOf(t *testing.T) {
	if TopicOf("members.member.created") != "members.member.v1" || TopicOf("x") != "x.v1" {
		t.Fatal("topic")
	}
}

func TestRelay(t *testing.T) {
	client, db := mongotest.Start(t)
	ctx := context.Background()
	ob := New(db)
	ev, _ := cloudevent.New(ctx, "members", "members.member.created", "m1", map[string]string{"a": "b"})
	m1, _ := FromEvent(ev)
	m2, _ := FromAudit(audit.New(ctx, "members", "members.member.create", "", audit.Success))
	err := mongox.WithTransaction(ctx, client, func(ctx context.Context) error { return ob.Add(ctx, m1, m2) })
	if err != nil {
		t.Fatal(err)
	}
	if err := ob.Add(ctx); err != nil {
		t.Fatal(err)
	}

	pub := &memPub{fail: true}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	r := NewRelay(db, pub, log)
	if _, err := r.Flush(ctx); err == nil {
		t.Fatal("expected publish error")
	}
	pub.fail = false
	n, err := r.Flush(ctx)
	if err != nil || n != 2 || pub.msgs[0].Topic != "members.member.v1" || pub.msgs[1].Topic != audit.Topic {
		t.Fatalf("flush: %d %v %+v", n, err, pub.msgs)
	}
	if n, _ := r.Flush(ctx); n != 0 {
		t.Fatal("messages not deleted")
	}

	// A second relay cannot take the lease while the first holds it.
	ok, err := r.lease.Acquire(ctx)
	other := NewRelay(db, pub, log)
	ok2, err2 := other.lease.Acquire(ctx)
	if !ok || err != nil || ok2 || err2 != nil {
		t.Fatalf("lease: %v %v %v %v", ok, err, ok2, err2)
	}

	// Run publishes new messages.
	_ = ob.Add(ctx, m1)
	runCtx, cancel := context.WithCancel(ctx)
	r.Interval = 10 * time.Millisecond
	done := make(chan error)
	go func() { done <- r.Run(runCtx) }()
	deadline := time.Now().Add(5 * time.Second)
	for pub.count() < 3 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	cancel()
	if err := <-done; err != nil || pub.count() != 3 {
		t.Fatalf("run: %v count=%d", err, pub.count())
	}
}
