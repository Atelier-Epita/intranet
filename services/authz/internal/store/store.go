// Package store persists roles, assignments, API keys, login history, settings and second factors
// in MongoDB.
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
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// Store gives access to the authz collections.
type Store struct {
	Client      *mongo.Client
	DB          *mongo.Database
	Events      *eventstore.Store
	Roles       *mongo.Collection
	Assignments *mongo.Collection
	Keys        *mongo.Collection
	Logins      *mongo.Collection
	Settings    *mongo.Collection
	Sites       *mongo.Collection
	Factors     *mongo.Collection
	Ceremonies  *mongo.Collection
	MFAFailures *mongo.Collection
	outbox      *outbox.Outbox
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{
		Client: client, DB: db, Events: eventstore.New(client, db, model.Service),
		Roles: db.Collection("roles"), Assignments: db.Collection("assignments"), Keys: db.Collection("api_keys"),
		Logins: db.Collection("logins"), Settings: db.Collection("settings"), Sites: db.Collection("sites"),
		Factors: db.Collection("mfa_factors"), Ceremonies: db.Collection("mfa_ceremonies"),
		MFAFailures: db.Collection("mfa_failures"), outbox: outbox.New(db),
	}
}

func keys(fields ...string) bson.D {
	d := bson.D{}
	for _, f := range fields {
		d = append(d, bson.E{Key: f, Value: 1})
	}
	return d
}

// EnsureIndexes creates every index.
func (s *Store) EnsureIndexes(ctx context.Context) error {
	if err := s.Events.EnsureIndexes(ctx); err != nil {
		return err
	}
	idx := map[*mongo.Collection][]mongo.IndexModel{
		s.Roles: {{Keys: keys("name", "project_id")}, {Keys: keys("scope", "project_id", "_id")}, {Keys: keys("keycloak_role")}},
		s.Assignments: {
			{Keys: keys("role_id", "subject_kind", "subject_id"), Options: options.Index().SetUnique(true).
				SetPartialFilterExpression(bson.D{{Key: "active", Value: true}})},
			{Keys: keys("subject_kind", "subject_id", "active")},
			{Keys: keys("role_id", "active", "_id")},
		},
		s.Keys:   {{Keys: keys("prefix"), Options: options.Index().SetUnique(true)}, {Keys: keys("owner_kind", "owner_id", "_id")}},
		s.Logins: {{Keys: keys("event_id"), Options: options.Index().SetUnique(true)}, {Keys: keys("user_id", "_id")}},
		s.Factors: {
			{Keys: keys("user_id", "pending", "_id")},
			{Keys: keys("credential_id"), Options: options.Index().SetUnique(true).
				SetPartialFilterExpression(bson.D{{Key: "credential_id", Value: bson.D{{Key: "$type", Value: "string"}}}})},
			{Keys: keys("pending_until"), Options: options.Index().SetExpireAfterSeconds(0)},
		},
		s.Ceremonies:  {{Keys: keys("expires_at"), Options: options.Index().SetExpireAfterSeconds(0)}},
		s.MFAFailures: {{Keys: keys("user_id", "at")}, {Keys: keys("at"), Options: options.Index().SetExpireAfterSeconds(int32(MFAFailureWindow.Seconds()))}},
	}
	for c, models := range idx {
		if err := mongox.EnsureIndexes(ctx, c, models...); err != nil {
			return err
		}
	}
	return nil
}

// Audited runs fn in a transaction that also enqueues the audit records.
func (s *Store) Audited(ctx context.Context, fn func(ctx context.Context) error, recs ...audit.Record) error {
	return mongox.WithTransaction(ctx, s.Client, func(ctx context.Context) error {
		if err := fn(ctx); err != nil {
			return err
		}
		msgs := make([]outbox.Message, 0, len(recs))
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

// findAll decodes every document matching filter.
func findAll[T any](ctx context.Context, c *mongo.Collection, filter bson.D, opts ...options.Lister[options.FindOptions]) ([]T, error) {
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

// page returns up to limit documents after the given _id, ascending.
func page[T any](ctx context.Context, c *mongo.Collection, filter bson.D, after string, limit int) ([]T, error) {
	return findAll[T](ctx, c, mongox.AfterID(filter, after),
		options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}).SetLimit(int64(limit)))
}

// findOne decodes one document; found is false when none matches.
func findOne[T any](ctx context.Context, c *mongo.Collection, filter bson.D) (T, bool, error) {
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
