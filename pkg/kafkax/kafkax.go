// Package kafkax wraps franz-go for publishing and consuming project topics.
package kafkax

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/pkg/sasl/scram"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/tlsx"
)

// Config holds Kafka connection settings.
type Config struct {
	Brokers  []string
	ClientID string
	// TLS is nil for clear connections.
	TLS *tls.Config
	// Username and Password enable SASL SCRAM-SHA-512.
	Username, Password string
}

// FromConfig returns the connection settings of clientID.
func FromConfig(k config.Kafka, clientID string) (Config, error) {
	t, err := tlsx.Client(k.TLS)
	if err != nil {
		return Config{}, fmt.Errorf("kafkax: %w", err)
	}
	return Config{Brokers: k.Brokers, ClientID: clientID, TLS: t, Username: k.Username, Password: k.Password}, nil
}

// client connects with opts.
func (c Config) client(opts ...kgo.Opt) (*kgo.Client, error) {
	opts = append(opts, kgo.SeedBrokers(c.Brokers...), kgo.ClientID(c.ClientID))
	if c.TLS != nil {
		opts = append(opts, kgo.DialTLSConfig(c.TLS))
	}
	if c.Username != "" {
		opts = append(opts, kgo.SASL(scram.Auth{User: c.Username, Pass: c.Password}.AsSha512Mechanism()))
	}
	return kgo.NewClient(opts...)
}

// Producer publishes messages with acks from all in-sync replicas.
type Producer struct {
	client *kgo.Client
}

// NewProducer connects a producer.
func NewProducer(cfg Config) (*Producer, error) {
	c, err := cfg.client(
		kgo.RequiredAcks(kgo.AllISRAcks()),
		kgo.AllowAutoTopicCreation(),
		kgo.ProducerLinger(5*time.Millisecond),
	)
	if err != nil {
		return nil, fmt.Errorf("kafkax: producer: %w", err)
	}
	return &Producer{client: c}, nil
}

// Publish implements outbox.Publisher.
func (p *Producer) Publish(ctx context.Context, msgs []outbox.Message) error {
	recs := make([]*kgo.Record, len(msgs))
	for i, m := range msgs {
		recs[i] = &kgo.Record{Topic: m.Topic, Key: []byte(m.Key), Value: m.Value,
			Headers: []kgo.RecordHeader{{Key: "message-id", Value: []byte(m.ID)}}}
	}
	return p.client.ProduceSync(ctx, recs...).FirstErr()
}

// Ping checks broker connectivity.
func (p *Producer) Ping(ctx context.Context) error { return p.client.Ping(ctx) }

// Close flushes and closes the producer.
func (p *Producer) Close() { p.client.Close() }

// Handler processes one record. Returning an error retries the record.
type Handler func(ctx context.Context, rec *kgo.Record) error

// Consumer reads topics within a consumer group, committing after success.
type Consumer struct {
	client     *kgo.Client
	log        *slog.Logger
	handler    Handler
	MaxRetries int
	Backoff    time.Duration
	dlq        *kgo.Client
}

// NewConsumer joins group on topics. Records failing MaxRetries times go to "<topic>.dlq".
func NewConsumer(cfg Config, group string, topics []string, h Handler, log *slog.Logger) (*Consumer, error) {
	c, err := cfg.client(
		kgo.ConsumerGroup(group),
		kgo.ConsumeTopics(topics...),
		kgo.DisableAutoCommit(),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
		kgo.AllowAutoTopicCreation(),
		kgo.RequiredAcks(kgo.AllISRAcks()),
	)
	if err != nil {
		return nil, fmt.Errorf("kafkax: consumer: %w", err)
	}
	return &Consumer{client: c, log: log, handler: h, MaxRetries: 5, Backoff: 500 * time.Millisecond, dlq: c}, nil
}

// Run consumes until ctx is cancelled.
func (c *Consumer) Run(ctx context.Context) error {
	defer c.client.Close()
	for {
		fetches := c.client.PollFetches(ctx)
		if ctx.Err() != nil {
			return nil
		}
		fetches.EachError(func(t string, p int32, err error) {
			c.log.WarnContext(ctx, "kafka fetch error", "topic", t, "partition", p, "err", err)
		})
		var failed bool
		fetches.EachRecord(func(rec *kgo.Record) {
			if !failed && !c.process(ctx, rec) {
				failed = true
			}
		})
		if failed {
			return ctx.Err()
		}
		if err := c.client.CommitUncommittedOffsets(ctx); err != nil && ctx.Err() == nil {
			c.log.WarnContext(ctx, "kafka commit failed", "err", err)
		}
	}
}

// process handles one record with retries; it returns false only if ctx ended.
func (c *Consumer) process(ctx context.Context, rec *kgo.Record) bool {
	var err error
	for attempt := range c.MaxRetries {
		if err = c.handler(ctx, rec); err == nil {
			return true
		}
		c.log.WarnContext(ctx, "kafka handler failed", "topic", rec.Topic, "offset", rec.Offset, "attempt", attempt+1, "err", err)
		select {
		case <-ctx.Done():
			return false
		case <-time.After(c.Backoff * time.Duration(attempt+1)):
		}
	}
	dead := &kgo.Record{Topic: rec.Topic + ".dlq", Key: rec.Key, Value: rec.Value, Headers: append(rec.Headers,
		kgo.RecordHeader{Key: "error", Value: []byte(err.Error())})}
	if perr := c.dlq.ProduceSync(ctx, dead).FirstErr(); perr != nil {
		c.log.ErrorContext(ctx, "kafka dead letter failed", "topic", rec.Topic, "err", perr)
		return false
	}
	return true
}
