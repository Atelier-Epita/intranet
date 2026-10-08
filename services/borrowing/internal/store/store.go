// Package store holds the borrowing MongoDB collections, indexes and write helpers.
package store

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
)

// Service is the service name used in events and audit records.
const Service = "borrowing"

// ResolvedStatuses are the sheet statuses that no longer hold any item.
var ResolvedStatuses = []string{"returned", "cancelled"}

// Store gives access to the borrowing database.
type Store struct {
	Client  *mongo.Client
	DB      *mongo.Database
	Events  *eventstore.Store
	outbox  *outbox.Outbox
	Sheets  *mongo.Collection
	Persons *mongo.Collection
	// Erasures holds member erasures deferred while the member still holds items.
	Erasures *mongo.Collection
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{
		Client: client, DB: db, Events: eventstore.New(client, db, Service), outbox: outbox.New(db),
		Sheets: db.Collection("sheets"), Persons: db.Collection("persons"),
		Erasures: db.Collection("member_erasures"),
	}
}

func idx(keys ...string) mongo.IndexModel {
	d := bson.D{}
	for _, k := range keys {
		d = append(d, bson.E{Key: k, Value: 1})
	}
	return mongo.IndexModel{Keys: d}
}

func partial(key string) mongo.IndexModel {
	return mongo.IndexModel{Keys: bson.D{{Key: key, Value: 1}}, Options: options.Index().
		SetPartialFilterExpression(bson.D{{Key: key, Value: bson.D{{Key: "$exists", Value: true}}}})}
}

// EnsureIndexes creates every index (one per query path).
func (s *Store) EnsureIndexes(ctx context.Context) error {
	sheets := []mongo.IndexModel{
		idx("site_id", "_id"), idx("status", "_id"), idx("project_id", "_id"), idx("created_by", "_id"),
		idx("borrower.member_id", "_id"), idx("borrower.person_id", "status"), idx("item_ids", "_id"),
		idx("search_terms", "_id"), idx("status", "due_at"),
	}
	persons := []mongo.IndexModel{
		idx("search_terms", "_id"), idx("status", "_id"), idx("site_ids", "_id"), partial("archive_at"), partial("shred_at"),
	}
	if err := mongox.EnsureIndexes(ctx, s.Sheets, sheets...); err != nil {
		return err
	}
	if err := mongox.EnsureIndexes(ctx, s.Persons, persons...); err != nil {
		return err
	}
	return s.Events.EnsureIndexes(ctx)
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

// Audit enqueues audit records (used alone for sensitive reads).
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

// Record returns an audit record for the principal in ctx.
func Record(ctx context.Context, action, resource string) audit.Record {
	return audit.New(ctx, Service, action, resource, audit.Success)
}

// Page reads up to limit documents matching filter after the given _id, ascending.
func Page[T any](ctx context.Context, c *mongo.Collection, filter bson.D, after string, limit int) ([]T, error) {
	cur, err := c.Find(ctx, mongox.AfterID(filter, after),
		options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}).SetLimit(int64(limit)))
	if err != nil {
		return nil, fmt.Errorf("store: find %s: %w", c.Name(), err)
	}
	out := []T{}
	if err := cur.All(ctx, &out); err != nil {
		return nil, fmt.Errorf("store: decode %s: %w", c.Name(), err)
	}
	return out, nil
}

// Get loads one document by ID from the primary; found is false when missing.
func Get[T any](ctx context.Context, c *mongo.Collection, id string) (T, bool, error) {
	var v T
	err := mongox.Primary(c).FindOne(ctx, bson.D{{Key: "_id", Value: id}}).Decode(&v)
	switch {
	case mongox.IsNotFound(err):
		return v, false, nil
	case err != nil:
		return v, false, fmt.Errorf("store: get %s: %w", c.Name(), err)
	}
	return v, true, nil
}
