// Package store holds the members MongoDB collections, indexes and write helpers.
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
const Service = "members"

// Store gives access to the members database.
type Store struct {
	Client *mongo.Client
	DB     *mongo.Database
	Events *eventstore.Store
	outbox *outbox.Outbox

	Members       *mongo.Collection
	Provisionings *mongo.Collection
	Statuses      *mongo.Collection
	Terms         *mongo.Collection
	Mandates      *mongo.Collection
	TrainingTypes *mongo.Collection
	Validations   *mongo.Collection
	RoleHistory   *mongo.Collection
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{
		Client: client, DB: db, Events: eventstore.New(client, db, Service), outbox: outbox.New(db),
		Members: db.Collection("members"), Provisionings: db.Collection("provisionings"),
		Statuses: db.Collection("statuses"), Terms: db.Collection("membership_terms"),
		Mandates: db.Collection("mandates"), TrainingTypes: db.Collection("training_types"),
		Validations: db.Collection("training_validations"), RoleHistory: db.Collection("role_history"),
	}
}

func idx(unique bool, keys ...string) mongo.IndexModel {
	d := bson.D{}
	for _, k := range keys {
		d = append(d, bson.E{Key: k, Value: 1})
	}
	m := mongo.IndexModel{Keys: d}
	if unique {
		m.Options = options.Index().SetUnique(true)
	}
	return m
}

// EnsureIndexes creates every index (one per query path).
func (s *Store) EnsureIndexes(ctx context.Context) error {
	email := mongo.IndexModel{Keys: bson.D{{Key: "workspace_email", Value: 1}}, Options: options.Index().SetUnique(true).
		SetPartialFilterExpression(bson.D{{Key: "workspace_email", Value: bson.D{{Key: "$exists", Value: true}}}})}
	purge := mongo.IndexModel{Keys: bson.D{{Key: "purge_at", Value: 1}}, Options: options.Index().
		SetPartialFilterExpression(bson.D{{Key: "purge_at", Value: bson.D{{Key: "$exists", Value: true}}}})}
	sets := []struct {
		c *mongo.Collection
		m []mongo.IndexModel
	}{
		{s.Members, []mongo.IndexModel{email, purge, idx(false, "search_terms", "_id"), idx(false, "status", "_id"),
			idx(false, "poles", "_id"), idx(false, "site_ids", "_id"), idx(false, "deleted_at", "_id")}},
		{s.Provisionings, []mongo.IndexModel{idx(true, "workspace_email")}},
		{s.Statuses, []mongo.IndexModel{idx(true, "key")}},
		{s.Terms, []mongo.IndexModel{idx(true, "member_id", "year"), idx(false, "year", "_id")}},
		{s.Mandates, []mongo.IndexModel{idx(false, "member_id", "_id")}},
		{s.TrainingTypes, []mongo.IndexModel{idx(false, "deleted_at", "_id")}},
		{s.Validations, []mongo.IndexModel{idx(true, "member_id", "training_id"), idx(false, "expires_at", "_id")}},
		{s.RoleHistory, []mongo.IndexModel{idx(false, "member_id", "at")}},
	}
	for _, set := range sets {
		if err := mongox.EnsureIndexes(ctx, set.c, set.m...); err != nil {
			return err
		}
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
