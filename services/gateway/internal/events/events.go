// Package events publishes gateway audit records and session events to Kafka.
//
// Publishing is asynchronous through a bounded buffer so that Kafka latency or
// outages never block requests; dropped messages are logged and counted.
package events

import (
	"context"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
)

// Source is the CloudEvents source of gateway events.
const Source = "gateway"

// Session event types (topic gateway.session.v1).
const (
	SessionCreated = "gateway.session.created"
	SessionFailed  = "gateway.session.failed"
	SessionEnded   = "gateway.session.ended"
)

// SessionData is the payload of session events. It never contains names or e-mails.
type SessionData struct {
	UserID    string `json:"user_id,omitempty"`
	IP        string `json:"ip,omitempty"`
	UserAgent string `json:"user_agent,omitempty"`
	Method    string `json:"method"`
	Reason    string `json:"reason,omitempty"`
	StepUp    bool   `json:"step_up,omitempty"`
}

// MaxUserAgent bounds the user agent length kept in events.
const MaxUserAgent = 256

// Truncate shortens a user agent to MaxUserAgent bytes.
func Truncate(ua string) string {
	if len(ua) > MaxUserAgent {
		return ua[:MaxUserAgent]
	}
	return ua
}

// Publisher sends messages to Kafka (kafkax.Producer).
type Publisher interface {
	Publish(ctx context.Context, msgs []outbox.Message) error
}

// Async buffers messages and publishes them in the background.
type Async struct {
	pub     Publisher
	ch      chan outbox.Message
	log     *slog.Logger
	Dropped atomic.Int64
}

const (
	maxBatch     = 100
	flushEvery   = 50 * time.Millisecond
	publishLimit = 5 * time.Second
)

// NewAsync returns a publisher buffering up to size messages.
func NewAsync(pub Publisher, size int, log *slog.Logger) *Async {
	return &Async{pub: pub, ch: make(chan outbox.Message, size), log: log}
}

// Enqueue adds messages without blocking; messages are dropped when the buffer is full.
func (a *Async) Enqueue(msgs ...outbox.Message) {
	for _, m := range msgs {
		select {
		case a.ch <- m:
		default:
			a.Dropped.Add(1)
			a.log.Warn("event buffer full, message dropped", "topic", m.Topic)
		}
	}
}

// Audit enqueues an audit record.
func (a *Async) Audit(r audit.Record) {
	m, err := outbox.FromAudit(r)
	if err != nil {
		a.log.Error("audit record dropped", "err", err)
		return
	}
	a.Enqueue(m)
}

// Session enqueues a session event keyed by the user ID.
func (a *Async) Session(ctx context.Context, typ string, d SessionData) {
	d.UserAgent = Truncate(d.UserAgent)
	e, err := cloudevent.New(ctx, Source, typ, d.UserID, d)
	if err != nil {
		a.log.Error("session event dropped", "err", err)
		return
	}
	m, err := outbox.FromEvent(e)
	if err != nil {
		a.log.Error("session event dropped", "err", err)
		return
	}
	a.Enqueue(m)
}

// Run publishes buffered messages until ctx ends, then flushes what is left.
func (a *Async) Run(ctx context.Context) error {
	t := time.NewTicker(flushEvery)
	defer t.Stop()
	var batch []outbox.Message
	for {
		select {
		case m := <-a.ch:
			if batch = append(batch, m); len(batch) >= maxBatch {
				batch = a.flush(ctx, batch)
			}
		case <-t.C:
			batch = a.flush(ctx, batch)
		case <-ctx.Done():
			for {
				select {
				case m := <-a.ch:
					batch = append(batch, m)
				default:
					a.flush(context.WithoutCancel(ctx), batch)
					return nil
				}
			}
		}
	}
}

func (a *Async) flush(ctx context.Context, batch []outbox.Message) []outbox.Message {
	if len(batch) == 0 {
		return batch
	}
	ctx, cancel := context.WithTimeout(ctx, publishLimit)
	defer cancel()
	if err := a.pub.Publish(ctx, batch); err != nil {
		a.Dropped.Add(int64(len(batch)))
		a.log.Error("event publish failed, messages dropped", "count", len(batch), "err", err)
	}
	return batch[:0]
}
