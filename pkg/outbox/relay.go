package outbox

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// Publisher delivers messages, returning only once all are acknowledged.
type Publisher interface {
	Publish(ctx context.Context, msgs []Message) error
}

const (
	lockID    = "outbox-relay"
	batchSize = 200
)

// Relay publishes outbox messages while holding a lease.
type Relay struct {
	coll     *mongo.Collection
	locks    *mongo.Collection
	pub      Publisher
	log      *slog.Logger
	owner    string
	Interval time.Duration
	Lease    time.Duration
}

// NewRelay returns a relay for db.
func NewRelay(db *mongo.Database, pub Publisher, log *slog.Logger) *Relay {
	return &Relay{
		coll: mongox.Primary(db.Collection(Collection)), locks: db.Collection("locks"),
		pub: pub, log: log, owner: ids.New(), Interval: 250 * time.Millisecond, Lease: 15 * time.Second,
	}
}

// Run publishes until ctx is cancelled.
func (r *Relay) Run(ctx context.Context) error {
	t := time.NewTicker(r.Interval)
	defer t.Stop()
	for {
		leader, err := r.acquire(ctx)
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

// acquire takes or renews the relay lease.
func (r *Relay) acquire(ctx context.Context) (bool, error) {
	now := time.Now()
	filter := bson.D{{Key: "_id", Value: lockID}, {Key: "$or", Value: bson.A{
		bson.D{{Key: "owner", Value: r.owner}},
		bson.D{{Key: "expires_at", Value: bson.D{{Key: "$lt", Value: now}}}},
	}}}
	update := bson.D{{Key: "$set", Value: bson.D{{Key: "owner", Value: r.owner}, {Key: "expires_at", Value: now.Add(r.Lease)}}}}
	err := r.locks.FindOneAndUpdate(ctx, filter, update, options.FindOneAndUpdate().SetUpsert(true)).Err()
	switch {
	case err == nil, errors.Is(err, mongo.ErrNoDocuments):
		return true, nil
	case mongox.IsDuplicate(err):
		return false, nil
	}
	return false, err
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
