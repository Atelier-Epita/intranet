// Package lease provides a MongoDB-backed lease so that only one replica runs a background job.
package lease

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// Lease is a named lock held for a duration and renewed by its owner.
type Lease struct {
	coll  *mongo.Collection
	name  string
	owner string
	ttl   time.Duration
}

// New returns a lease stored in the "locks" collection of db.
func New(db *mongo.Database, name string, ttl time.Duration) *Lease {
	return &Lease{coll: db.Collection("locks"), name: name, owner: ids.New(), ttl: ttl}
}

// Acquire takes or renews the lease; it reports whether this process holds it.
func (l *Lease) Acquire(ctx context.Context) (bool, error) {
	now := time.Now()
	filter := bson.D{{Key: "_id", Value: l.name}, {Key: "$or", Value: bson.A{
		bson.D{{Key: "owner", Value: l.owner}},
		bson.D{{Key: "expires_at", Value: bson.D{{Key: "$lt", Value: now}}}},
	}}}
	update := bson.D{{Key: "$set", Value: bson.D{{Key: "owner", Value: l.owner}, {Key: "expires_at", Value: now.Add(l.ttl)}}}}
	err := l.coll.FindOneAndUpdate(ctx, filter, update, options.FindOneAndUpdate().SetUpsert(true)).Err()
	switch {
	case err == nil, errors.Is(err, mongo.ErrNoDocuments):
		return true, nil
	case mongox.IsDuplicate(err):
		return false, nil
	}
	return false, err
}

// Release gives the lease up if held.
func (l *Lease) Release(ctx context.Context) error {
	_, err := l.coll.DeleteOne(ctx, bson.D{{Key: "_id", Value: l.name}, {Key: "owner", Value: l.owner}})
	return err
}

// RunEvery calls job every interval while holding the lease, until ctx is cancelled.
// Job errors are logged and do not stop the loop.
func RunEvery(ctx context.Context, l *Lease, interval time.Duration, log *slog.Logger, job func(context.Context) error) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		if ok, err := l.Acquire(ctx); err != nil {
			log.WarnContext(ctx, "lease acquire failed", "lease", l.name, "err", err)
		} else if ok {
			if err := job(ctx); err != nil && ctx.Err() == nil {
				log.ErrorContext(ctx, "job failed", "lease", l.name, "err", err)
			}
		}
		select {
		case <-ctx.Done():
			_ = l.Release(context.WithoutCancel(ctx))
			return
		case <-t.C:
		}
	}
}

// Every is RunEvery under the lease name, held for two intervals, for jobs returning the number of
// items processed; non-zero counts are logged with the message what.
func Every(ctx context.Context, db *mongo.Database, name string, interval time.Duration, log *slog.Logger, what string,
	job func(context.Context) (int, error)) {
	RunEvery(ctx, New(db, name, 2*interval), interval, log, func(ctx context.Context) error {
		n, err := job(ctx)
		if n > 0 {
			log.InfoContext(ctx, what, "count", n)
		}
		return err
	})
}
