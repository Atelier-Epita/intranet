// Package store holds the bank-sync MongoDB collections, indexes and generic helpers.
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

// Service is the service name used in events and audit records.
const Service = "bank-sync"

// Store gives access to the bank-sync database.
type Store struct {
	Client *mongo.Client
	DB     *mongo.Database
	outbox *outbox.Outbox

	Connections  *mongo.Collection
	Accounts     *mongo.Collection
	Transactions *mongo.Collection
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{
		Client: client, DB: db, outbox: outbox.New(db),
		Connections: db.Collection("connections"), Accounts: db.Collection("accounts"),
		Transactions: db.Collection("transactions"),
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

func desc(keys ...string) mongo.IndexModel {
	d := bson.D{}
	for i, k := range keys {
		v := -1
		if i == 0 {
			v = 1
		}
		d = append(d, bson.E{Key: k, Value: v})
	}
	return mongo.IndexModel{Keys: d}
}

// EnsureIndexes creates every index (one per query path).
func (s *Store) EnsureIndexes(ctx context.Context) error {
	sets := []struct {
		c *mongo.Collection
		m []mongo.IndexModel
	}{
		{s.Connections, []mongo.IndexModel{idx("deleted_at", "site_id", "_id"), idx("status", "expires_at")}},
		{s.Accounts, []mongo.IndexModel{unique("connection_id", "ref"), idx("site_id", "_id")}},
		{s.Transactions, []mongo.IndexModel{
			unique("account_id", "provider_id"),
			desc("account_id", "booking_date", "_id"), desc("site_id", "booking_date", "_id"),
			{Keys: bson.D{{Key: "booking_date", Value: -1}, {Key: "_id", Value: -1}}},
		}},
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

// Enqueue adds outbox messages; call it with a transaction context.
func (s *Store) Enqueue(ctx context.Context, msgs ...outbox.Message) error {
	return s.outbox.Add(ctx, msgs...)
}

// Message builds an outbox message for an event of the given site.
func Message(ctx context.Context, typ, subject, site string, data any) (outbox.Message, error) {
	ev, err := cloudevent.New(ctx, Service, typ, subject, data)
	if err != nil {
		return outbox.Message{}, err
	}
	ev.Site = site
	return outbox.FromEvent(ev)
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
