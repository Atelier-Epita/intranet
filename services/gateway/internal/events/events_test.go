package events_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/events"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/testutil"
)

func TestPublish(t *testing.T) {
	pub := &testutil.Publisher{}
	a := events.NewAsync(pub, 10, testkit.Logger())
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() { done <- a.Run(ctx) }()

	a.Audit(audit.New(ctx, events.Source, "gateway.apikey.request", "", audit.Success))
	a.Session(ctx, events.SessionCreated, events.SessionData{
		UserID: "u1", IP: "192.0.2.1", UserAgent: strings.Repeat("x", 400), Method: "dev",
	})
	deadline := time.Now().Add(2 * time.Second)
	for len(pub.Messages("gateway.session.v1")) == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if len(pub.Messages(audit.Topic)) != 1 {
		t.Fatal("audit record not published")
	}
	msgs := pub.Messages("gateway.session.v1")
	if len(msgs) != 1 || msgs[0].Key != "u1" {
		t.Fatalf("session event: %+v", msgs)
	}
	var e cloudevent.Event
	_ = json.Unmarshal(msgs[0].Value, &e)
	var d events.SessionData
	if err := e.Decode(&d); err != nil || e.Type != events.SessionCreated || len(d.UserAgent) != 256 {
		t.Fatalf("event: %+v %+v", e, d)
	}
}

func TestDrainOnShutdownAndDrops(t *testing.T) {
	pub := &testutil.Publisher{}
	a := events.NewAsync(pub, 2, testkit.Logger())
	a.Enqueue(outbox.Message{Topic: "t"}, outbox.Message{Topic: "t"}, outbox.Message{Topic: "t"})
	if a.Dropped.Load() != 1 {
		t.Fatalf("dropped = %d", a.Dropped.Load())
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_ = a.Run(ctx)
	if len(pub.Messages("t")) != 2 {
		t.Fatal("buffer not drained on shutdown")
	}
	pub.Err = errors.New("kafka down")
	a.Enqueue(outbox.Message{Topic: "t"})
	_ = a.Run(ctx)
	if a.Dropped.Load() != 2 {
		t.Fatalf("publish failure not counted: %d", a.Dropped.Load())
	}
}

func TestBatchFlush(t *testing.T) {
	pub := &testutil.Publisher{}
	a := events.NewAsync(pub, 500, testkit.Logger())
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() { done <- a.Run(ctx) }()
	for range 250 {
		a.Enqueue(outbox.Message{Topic: "t"})
	}
	deadline := time.Now().Add(2 * time.Second)
	for len(pub.Messages("t")) < 250 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	if err := <-done; err != nil && !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if n := len(pub.Messages("t")); n != 250 {
		t.Fatalf("published %d", n)
	}
}
