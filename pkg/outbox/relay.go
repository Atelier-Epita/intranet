package outbox

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/lease"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// Publisher delivers messages, returning only once all are acknowledged.
type Publisher interface {
	Publish(ctx context.Context, msgs []Message) error
}

const (
	lockID    = "outbox-relay"
	lockTTL   = 15 * time.Second
	batchSize = 200
)

// Relay publishes outbox messages while holding a lease.
type Relay struct {
	coll     *mongo.Collection
	lease    *lease.Lease
	pub      Publisher
	log      *slog.Logger
	Interval time.Duration
}

// NewRelay returns a relay for db.
func NewRelay(db *mongo.Database, pub Publisher, log *slog.Logger) *Relay {
	return &Relay{
		coll: mongox.Primary(db.Collection(Collection)), lease: lease.New(db, lockID, lockTTL),
		pub: pub, log: log, Interval: 250 * time.Millisecond,
	}
}

// Run publishes until ctx is cancelled.
func (r *Relay) Run(ctx context.Context) error {
	t := time.NewTicker(r.Interval)
	defer t.Stop()
	for {
		leader, err := r.lease.Acquire(ctx)
		if err != nil && ctx.Err() == nil {
			r.log.WarnContext(ctx, "outbox lease failed", "err", err)
		}
		for leader && ctx.Err() == nil {
			n, err := r.Flush(ctx)
			if err != nil {
				r.log.WarnContext(ctx, "outbox flush failed", "err", err)
			}
			if n < batchSize || err != nil {
				break
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

// Flush publishes one batch and deletes it; it returns the number of messages sent.
func (r *Relay) Flush(ctx context.Context) (int, error) {
	cur, err := r.coll.Find(ctx, bson.D{}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}).SetLimit(batchSize))
	if err != nil {
		return 0, fmt.Errorf("outbox: read: %w", err)
	}
	var msgs []Message
	if err := cur.All(ctx, &msgs); err != nil {
		return 0, fmt.Errorf("outbox: decode: %w", err)
	}
	if len(msgs) == 0 {
		return 0, nil
	}
	if err := r.pub.Publish(ctx, msgs); err != nil {
		return 0, fmt.Errorf("outbox: publish: %w", err)
	}
	idList := make(bson.A, len(msgs))
	for i, m := range msgs {
		idList[i] = m.ID
	}
	if _, err := r.coll.DeleteMany(ctx, bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: idList}}}}); err != nil {
		return len(msgs), fmt.Errorf("outbox: delete: %w", err)
	}
	return len(msgs), nil
}
