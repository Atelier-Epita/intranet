// Package store holds the inventory MongoDB collections, indexes and write helpers.
package store

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
)

// Service is the service name used in events and audit records.
const Service = "inventory"

// Store gives access to the inventory database.
type Store struct {
	Client *mongo.Client
	DB     *mongo.Database
	Events *eventstore.Store
	outbox *outbox.Outbox

	Items         *mongo.Collection
	Locations     *mongo.Collection
	LocationTypes *mongo.Collection
	SiteSettings  *mongo.Collection
	Plans         *mongo.Collection
	Issues        *mongo.Collection
	EventLog      *mongo.Collection
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{
		Client: client, DB: db, Events: eventstore.New(client, db, Service), outbox: outbox.New(db),
		Items: db.Collection("items"), Locations: db.Collection("locations"),
		LocationTypes: db.Collection("location_types"), SiteSettings: db.Collection("site_settings"),
		Plans: db.Collection("maintenance_plans"), Issues: db.Collection("issues"),
		EventLog: db.Collection(eventstore.Collection),
	}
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

// Message builds an outbox message for an event that is not part of an aggregate stream.
func Message(ctx context.Context, typ, subject, site string, data any) (outbox.Message, error) {
	ev, err := cloudevent.New(ctx, Service, typ, subject, data)
	if err != nil {
		return outbox.Message{}, err
	}
	ev.Site = site
	return outbox.FromEvent(ev)
}

// Publish enqueues an event (outside any aggregate stream) and audit records in one transaction.
func (s *Store) Publish(ctx context.Context, typ, subject, site string, data any, recs ...audit.Record) error {
	m, err := Message(ctx, typ, subject, site, data)
	if err != nil {
		return err
	}
	return s.Tx(ctx, recs, func(ctx context.Context) error { return s.Enqueue(ctx, m) })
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
	return FindOne[T](ctx, c, bson.D{{Key: "_id", Value: id}})
}

// FindOne loads the first document matching filter from the primary.
func FindOne[T any](ctx context.Context, c *mongo.Collection, filter bson.D) (T, bool, error) {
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
