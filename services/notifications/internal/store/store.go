// Package store holds the notifications MongoDB collections, indexes and generic helpers.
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
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
)

// Store gives access to the notifications database.
type Store struct {
	Client *mongo.Client
	DB     *mongo.Database
	outbox *outbox.Outbox

	Notifications *mongo.Collection
	Deliveries    *mongo.Collection
	Webhooks      *mongo.Collection
	Preferences   *mongo.Collection
	Broadcasts    *mongo.Collection
	// Creators maps finance invoices to their creator (for "invoice paid").
	Creators *mongo.Collection
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{
		Client: client, DB: db, outbox: outbox.New(db),
		Notifications: db.Collection("notifications"), Deliveries: db.Collection("deliveries"),
		Webhooks: db.Collection("webhooks"), Preferences: db.Collection("preferences"),
		Broadcasts: db.Collection("broadcasts"), Creators: db.Collection("invoice_creators"),
	}
}

func idx(keys ...string) mongo.IndexModel {
	d := bson.D{}
	for _, k := range keys {
		d = append(d, bson.E{Key: k, Value: 1})
	}
	return mongo.IndexModel{Keys: d}
}

func unique(keys ...string) mongo.IndexModel {
	m := idx(keys...)
	m.Options = options.Index().SetUnique(true)
	return m
}

// EnsureIndexes creates every index (one per query path).
func (s *Store) EnsureIndexes(ctx context.Context) error {
	sets := []struct {
		c *mongo.Collection
		m []mongo.IndexModel
	}{
		{s.Notifications, []mongo.IndexModel{unique("event_id", "user_id"), idx("user_id", "_id"), idx("user_id", "read_at", "_id")}},
		{s.Deliveries, []mongo.IndexModel{
			unique("key"), idx("status", "next_attempt_at"), idx("user_id", "_id"), idx("webhook_id", "_id"),
		}},
		{s.Webhooks, []mongo.IndexModel{idx("scope", "owner_id", "_id"), idx("owner_id", "kind", "active")}},
		{s.Preferences, []mongo.IndexModel{idx("user_id"), idx("type", "channels")}},
		{s.Broadcasts, nil},
	}
	for _, set := range sets {
		if err := mongox.EnsureIndexes(ctx, set.c, set.m...); err != nil {
			return err
		}
	}
	return nil
}

// Tx runs fn in a transaction that also enqueues the audit records.
func (s *Store) Tx(ctx context.Context, recs []audit.Record, fn func(ctx context.Context) error) error {
	return mongox.WithTransaction(ctx, s.Client, func(ctx context.Context) error {
		if err := fn(ctx); err != nil {
			return err
		}
		return s.Audit(ctx, recs...)
	})
}

// Audit enqueues audit records.
func (s *Store) Audit(ctx context.Context, recs ...audit.Record) error {
	msgs := make([]outbox.Message, 0, len(recs))
	for _, r := range recs {
		m, err := outbox.FromAudit(r)
		if err != nil {
			return err
		}
		msgs = append(msgs, m)
	}
	return s.outbox.Add(ctx, msgs...)
}

// Publish enqueues an event of this service.
func (s *Store) Publish(ctx context.Context, typ, subject string, data any) error {
	ev, err := cloudevent.New(ctx, model.Service, typ, subject, data)
	if err != nil {
		return err
	}
	m, err := outbox.FromEvent(ev)
	if err != nil {
		return err
	}
	return s.outbox.Add(ctx, m)
}

// Record returns an audit record for the principal in ctx.
func Record(ctx context.Context, action, resource string) audit.Record {
	return audit.New(ctx, model.Service, action, resource, audit.Success)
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

// Page reads up to limit documents matching filter, newest first, before the given _id.
func Page[T any](ctx context.Context, c *mongo.Collection, filter bson.D, before string, limit int) ([]T, error) {
	if before != "" {
		filter = append(filter, bson.E{Key: "_id", Value: bson.D{{Key: "$lt", Value: before}}})
	}
	return Find[T](ctx, c, filter, options.Find().SetSort(bson.D{{Key: "_id", Value: -1}}).SetLimit(int64(limit)))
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

// InsertIgnoringDuplicates inserts docs unordered and ignores duplicate key errors (idempotent
// writes); it returns the number of inserted documents.
func InsertIgnoringDuplicates(ctx context.Context, c *mongo.Collection, docs []any) (int, error) {
	if len(docs) == 0 {
		return 0, nil
	}
	res, err := c.InsertMany(ctx, docs, options.InsertMany().SetOrdered(false))
	n := 0
	if res != nil {
		n = len(res.InsertedIDs)
	}
	if err == nil {
		return n, nil
	}
	if bwe, ok := errors.AsType[mongo.BulkWriteException](err); ok {
		for _, we := range bwe.WriteErrors {
			if we.Code != 11000 {
				return n, fmt.Errorf("store: insert %s: %w", c.Name(), err)
			}
		}
		return len(docs) - len(bwe.WriteErrors), nil
	}
	return n, fmt.Errorf("store: insert %s: %w", c.Name(), err)
}
