package kafkax

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/kafkax/kafkatest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
)

func TestProduceConsume(t *testing.T) {
	ctx := context.Background()
	brokers := kafkatest.Start(t)
	cfg := Config{Brokers: brokers, ClientID: "test"}
	p, err := NewProducer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if err := p.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	if err := p.Publish(ctx, []outbox.Message{
		{ID: "1", Topic: "t.a.v1", Key: "k", Value: []byte("ok")},
		{ID: "2", Topic: "t.a.v1", Key: "k", Value: []byte("bad")},
		{ID: "3", Topic: "t.a.v1", Key: "k", Value: []byte("ok")},
	}); err != nil {
		t.Fatal(err)
	}

	var ok atomic.Int32
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	c, err := NewConsumer(cfg, "g1", []string{"t.a.v1"}, func(_ context.Context, r *kgo.Record) error {
		if string(r.Value) == "bad" {
			return errors.New("poison")
		}
		ok.Add(1)
		return nil
	}, log)
	if err != nil {
		t.Fatal(err)
	}
	c.MaxRetries, c.Backoff = 2, time.Millisecond
	runCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	done := make(chan error)
	go func() { done <- c.Run(runCtx) }()
	for ok.Load() < 2 && runCtx.Err() == nil {
		time.Sleep(50 * time.Millisecond)
	}
	cancel()
	if err := <-done; err != nil && !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if ok.Load() != 2 {
		t.Fatalf("processed %d", ok.Load())
	}

	// The poison record ended in the dead letter topic.
	dl, _ := kgo.NewClient(kgo.SeedBrokers(brokers...), kgo.ConsumeTopics("t.a.v1.dlq"),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()))
	defer dl.Close()
	fctx, fcancel := context.WithTimeout(ctx, 20*time.Second)
	defer fcancel()
	recs := dl.PollFetches(fctx).Records()
	if len(recs) != 1 || string(recs[0].Value) != "bad" {
		t.Fatalf("dlq records: %d", len(recs))
	}
}
