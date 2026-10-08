// Package store holds the devices MongoDB collections, indexes and generic helpers.
package store

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
)

// Service is the service name used in events, audit records and the service principal.
const Service = "devices"

// Store gives access to the devices database.
type Store struct {
	Client *mongo.Client
	DB     *mongo.Database
	outbox *outbox.Outbox

	Devices  *mongo.Collection
	Jobs     *mongo.Collection
	Prints   *mongo.Collection
	Counters *mongo.Collection
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{
		Client: client, DB: db, outbox: outbox.New(db),
		Devices: db.Collection("devices"), Jobs: db.Collection("jobs"), Prints: db.Collection("prints"),
		Counters: db.Collection("counters"),
	}
}

func idx(keys ...string) mongo.IndexModel {
	d := bson.D{}
	for _, k := range keys {
		d = append(d, bson.E{Key: k, Value: 1})
	}
	return mongo.IndexModel{Keys: d}
}

// newest sorts the last key (the _id) descending.
func newest(keys ...string) mongo.IndexModel {
	m := idx(keys...)
	d := m.Keys.(bson.D)
	d[len(d)-1].Value = -1
	return m
}

// EnsureIndexes creates every index (one per query path).
func (s *Store) EnsureIndexes(ctx context.Context) error {
	unique := idx("device_id", "moonraker_job_id")
	unique.Options = options.Index().SetUnique(true)
	source := idx("source_id")
	source.Options = options.Index().SetUnique(true).SetSparse(true)
	sets := []struct {
		c *mongo.Collection
		m []mongo.IndexModel
	}{
		{s.Devices, []mongo.IndexModel{
			idx("deleted_at", "site_id", "_id"), idx("deleted_at", "kind", "_id"), idx("deleted_at", "status", "_id"),
			idx("kind", "moonraker.enabled"), idx("status", "last_seen_at"),
		}},
		{s.Jobs, []mongo.IndexModel{
			source, idx("device_id", "status", "_id"), idx("site_id", "type", "status", "device_id", "_id"),
			idx("status", "delivered_at"), idx("status", "started_at"), idx("consumables.status"),
			newest("site_id", "_id"), newest("device_id", "_id"), newest("type", "_id"),
		}},
		{s.Prints, []mongo.IndexModel{unique, newest("device_id", "_id"), idx("stock.status")}},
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

// Publish enqueues an event of the given site; call it with a transaction context.
func (s *Store) Publish(ctx context.Context, typ, subject, site string, data any) error {
	ev, err := cloudevent.New(ctx, Service, typ, subject, data)
	if err != nil {
		return err
	}
	ev.Site = site
	m, err := outbox.FromEvent(ev)
	if err != nil {
		return err
	}
	return s.outbox.Add(ctx, m)
}

// Record returns an audit record for the principal in ctx.
func Record(ctx context.Context, action, resource string) audit.Record {
	return audit.New(ctx, Service, action, resource, audit.Success)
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

// PageDesc reads up to limit documents matching filter before the given _id, newest first.
func PageDesc[T any](ctx context.Context, c *mongo.Collection, filter bson.D, before string, limit int) ([]T, error) {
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

// Next increments and returns the named counter (round robin).
func (s *Store) Next(ctx context.Context, name string) (int64, error) {
	var out struct {
		N int64 `bson:"n"`
	}
	err := s.Counters.FindOneAndUpdate(ctx, ByID(name), bson.D{{Key: "$inc", Value: bson.D{{Key: "n", Value: 1}}}},
		options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)).Decode(&out)
	if err != nil {
		return 0, fmt.Errorf("store: counter %s: %w", name, err)
	}
	return out.N, nil
}
