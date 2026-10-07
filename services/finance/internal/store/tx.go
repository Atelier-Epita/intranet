package store

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
)

// ErrConflict is returned when a document changed since it was loaded.
var ErrConflict = errors.New("store: concurrent modification")

// Event is a domain event to publish; Type is "finance.<aggregate>.<event>".
type Event struct {
	Type    string
	Subject string
	Site    string
	Data    any
}

// Effects are the events and audit records committed with a transaction.
type Effects struct {
	Events []Event
	Audit  []audit.Record
}

// Add appends the effects of o.
func (e *Effects) Add(o Effects) {
	e.Events = append(e.Events, o.Events...)
	e.Audit = append(e.Audit, o.Audit...)
}

// Record returns an audit record for the principal in ctx.
func Record(ctx context.Context, action, resource string) audit.Record {
	return audit.New(ctx, Service, action, resource, audit.Success)
}

// Tx runs fn in a transaction (retried on transient errors) and enqueues the effects it returns.
func (s *Store) Tx(ctx context.Context, fn func(ctx context.Context) (Effects, error)) error {
	return mongox.WithTransaction(ctx, s.Client, func(ctx context.Context) error {
		eff, err := fn(ctx)
		if err != nil {
			return err
		}
		return s.Enqueue(ctx, eff)
	})
}

// Enqueue writes effects to the outbox (call it within a transaction).
func (s *Store) Enqueue(ctx context.Context, eff Effects) error {
	msgs := make([]outbox.Message, 0, len(eff.Events)+len(eff.Audit))
	for _, e := range eff.Events {
		ev, err := cloudevent.New(ctx, Service, e.Type, e.Subject, e.Data)
		if err != nil {
			return err
		}
		ev.Site = e.Site
		m, err := outbox.FromEvent(ev)
		if err != nil {
			return err
		}
		msgs = append(msgs, m)
	}
	for _, r := range eff.Audit {
		m, err := outbox.FromAudit(r)
		if err != nil {
			return err
		}
		msgs = append(msgs, m)
	}
	return s.outbox.Add(ctx, msgs...)
}

// Put writes doc with the given version: inserted when version is 1, otherwise replaced only
// when the stored version is version-1 (ErrConflict otherwise).
func Put(ctx context.Context, c *mongo.Collection, id string, version int64, doc any) error {
	if version <= 1 {
		if _, err := c.InsertOne(ctx, doc); err != nil {
			if mongox.IsDuplicate(err) {
				return ErrConflict
			}
			return fmt.Errorf("store: insert %s: %w", c.Name(), err)
		}
		return nil
	}
	res, err := c.ReplaceOne(ctx, bson.D{{Key: "_id", Value: id}, {Key: "version", Value: version - 1}}, doc)
	if err != nil {
		return fmt.Errorf("store: replace %s: %w", c.Name(), err)
	}
	if res.MatchedCount == 0 {
		return ErrConflict
	}
	return nil
}

// EnsureCounter creates a counter at zero when missing (outside transactions, so that
// concurrent first uses do not race on the upsert).
func (s *Store) EnsureCounter(ctx context.Context, key string) error {
	_, err := s.Counters.UpdateOne(ctx, ByID(key),
		bson.D{{Key: "$setOnInsert", Value: bson.D{{Key: "seq", Value: int64(0)}}}}, options.UpdateOne().SetUpsert(true))
	if err != nil && !mongox.IsDuplicate(err) {
		return fmt.Errorf("store: counter %s: %w", key, err)
	}
	return nil
}

// NextSeq increments a counter and returns its new value. Called within a transaction, the
// increment is rolled back with it, so sequences have no gaps; concurrent transactions
// conflict on the counter document and are retried by the driver.
func (s *Store) NextSeq(ctx context.Context, key string) (int64, error) {
	var out struct {
		Seq int64 `bson:"seq"`
	}
	err := s.Counters.FindOneAndUpdate(ctx, ByID(key), bson.D{{Key: "$inc", Value: bson.D{{Key: "seq", Value: int64(1)}}}},
		options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)).Decode(&out)
	if err != nil {
		return 0, fmt.Errorf("store: counter %s: %w", key, err)
	}
	return out.Seq, nil
}

// Find reads the documents matching filter with the given options.
func Find[T any](ctx context.Context, c *mongo.Collection, filter bson.D, opts ...options.Lister[options.FindOptions]) ([]T, error) {
	cur, err := c.Find(ctx, filter, opts...)
	if err != nil {
		return nil, fmt.Errorf("store: find %s: %w", c.Name(), err)
	}
	out := []T{}
	if err := cur.All(ctx, &out); err != nil {
		return nil, fmt.Errorf("store: decode %s: %w", c.Name(), err)
	}
	return out, nil
}

// Page reads up to limit documents matching filter after the given _id, ascending.
func Page[T any](ctx context.Context, c *mongo.Collection, filter bson.D, after string, limit int) ([]T, error) {
	return Find[T](ctx, c, mongox.AfterID(filter, after),
		options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}).SetLimit(int64(limit)))
}

// Get loads one document matching filter from the primary; found is false when missing.
func Get[T any](ctx context.Context, c *mongo.Collection, filter bson.D) (T, bool, error) {
	var v T
	err := mongox.Primary(c).FindOne(ctx, filter).Decode(&v)
	switch {
	case mongox.IsNotFound(err):
		return v, false, nil
	case err != nil:
		return v, false, fmt.Errorf("store: get %s: %w", c.Name(), err)
	}
	return v, true, nil
}

// ByID returns the filter on _id.
func ByID(id string) bson.D { return bson.D{{Key: "_id", Value: id}} }
