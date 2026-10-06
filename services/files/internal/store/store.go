// Package store holds the files MongoDB collection, indexes and transactional write helpers.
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
const Service = "files"

// Store gives access to the files database.
type Store struct {
	Client *mongo.Client
	DB     *mongo.Database
	Files  *mongo.Collection
	outbox *outbox.Outbox
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{Client: client, DB: db, Files: db.Collection("files"), outbox: outbox.New(db)}
}

// EnsureIndexes creates one index per query path.
func (s *Store) EnsureIndexes(ctx context.Context) error {
	partial := func(field string) *options.IndexOptionsBuilder {
		return options.Index().SetPartialFilterExpression(bson.D{{Key: field, Value: bson.D{{Key: "$type", Value: "date"}}}})
	}
	return mongox.EnsureIndexes(ctx, s.Files,
		mongo.IndexModel{Keys: bson.D{{Key: "owner", Value: 1}, {Key: "deleted_at", Value: 1}, {Key: "_id", Value: 1}}},
		mongo.IndexModel{Keys: bson.D{{Key: "purge_at", Value: 1}}, Options: partial("purge_at")},
	)
}

// Tx runs fn in a transaction that also enqueues audit records and events.
func (s *Store) Tx(ctx context.Context, recs []audit.Record, events []cloudevent.Event, fn func(ctx context.Context) error) error {
	return mongox.WithTransaction(ctx, s.Client, func(ctx context.Context) error {
		if err := fn(ctx); err != nil {
			return err
		}
		msgs := make([]outbox.Message, 0, len(recs)+len(events))
		for _, e := range events {
			m, err := outbox.FromEvent(e)
			if err != nil {
				return err
			}
			msgs = append(msgs, m)
		}
		for _, r := range recs {
			m, err := outbox.FromAudit(r)
			if err != nil {
				return err
			}
			msgs = append(msgs, m)
		}
		return s.outbox.Add(ctx, msgs...)
	})
}

// Record returns an audit record for the principal in ctx.
func Record(ctx context.Context, action, resource string) audit.Record {
	return audit.New(ctx, Service, action, resource, audit.Success)
}

// Find reads up to limit documents matching filter after the given _id, ascending.
func Find[T any](ctx context.Context, c *mongo.Collection, filter bson.D, after string, limit int) ([]T, error) {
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
