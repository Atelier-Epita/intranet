// Package store holds the projects MongoDB collections, indexes and generic helpers.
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
const Service = "projects"

// Store gives access to the projects database.
type Store struct {
	Client *mongo.Client
	DB     *mongo.Database
	Events *eventstore.Store
	outbox *outbox.Outbox

	// Projects holds the current state of every project aggregate.
	Projects *mongo.Collection
	Needs    *mongo.Collection
	Products *mongo.Collection
	Costs    *mongo.Collection
	// OrderArticles, OrderItems and OrderTasks track the production of textile orders.
	OrderArticles *mongo.Collection
	OrderItems    *mongo.Collection
	OrderTasks    *mongo.Collection
	OrderLinks    *mongo.Collection
	// OrderEvents is the progress log of the orders.
	OrderEvents *mongo.Collection
	// Roles maps authz project role IDs to their project.
	Roles *mongo.Collection
	// Memberships mirrors the authz assignments of project roles to users.
	Memberships *mongo.Collection
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{
		Client: client, DB: db, Events: eventstore.New(client, db, Service), outbox: outbox.New(db),
		Projects: db.Collection("projects"), Needs: db.Collection("needs"), Products: db.Collection("products"),
		Costs: db.Collection("cost_entries"), Roles: db.Collection("project_roles"),
		Memberships: db.Collection("memberships"), OrderArticles: db.Collection("order_articles"),
		OrderItems: db.Collection("order_items"), OrderTasks: db.Collection("order_tasks"),
		OrderLinks: db.Collection("order_links"), OrderEvents: db.Collection("order_events"),
	}
}

func idx(keys ...string) mongo.IndexModel {
	d := bson.D{}
	for _, k := range keys {
		d = append(d, bson.E{Key: k, Value: 1})
	}
	return mongo.IndexModel{Keys: d}
}

// EnsureIndexes creates every index (one per query path).
func (s *Store) EnsureIndexes(ctx context.Context) error {
	partial := func(key string) mongo.IndexModel {
		return mongo.IndexModel{Keys: bson.D{{Key: key, Value: 1}}, Options: options.Index().
			SetPartialFilterExpression(bson.D{{Key: key, Value: bson.D{{Key: "$exists", Value: true}}}})}
	}
	sets := []struct {
		c *mongo.Collection
		m []mongo.IndexModel
	}{
		{s.Projects, []mongo.IndexModel{
			partial("purge_at"), idx("deleted_at", "_id"), idx("site_id", "_id"), idx("status", "_id"),
			idx("member_ids", "_id"), idx("owner_id", "_id"), idx("tags", "_id"), idx("search_terms", "_id"),
			idx("customer_id", "_id"), idx("roles.state", "roles.next_attempt_at"),
		}},
		{s.Needs, []mongo.IndexModel{idx("project_id", "_id"), idx("project_id", "status", "_id")}},
		{s.Products, []mongo.IndexModel{idx("project_id", "_id")}},
		{s.Costs, []mongo.IndexModel{idx("project_id", "_id")}},
		{s.OrderArticles, []mongo.IndexModel{idx("project_id", "_id")}},
		{s.OrderItems, []mongo.IndexModel{
			idx("project_id", "_id"), idx("project_id", "article_id", "_id"), idx("project_id", "status", "_id"),
			idx("project_id", "search_terms"),
			// One reserved garment per member.
			{Keys: bson.D{{Key: "reserved_by", Value: 1}}, Options: options.Index().SetUnique(true).
				SetPartialFilterExpression(bson.D{{Key: "reserved_by", Value: bson.D{{Key: "$exists", Value: true}}}})},
		}},
		{s.OrderEvents, []mongo.IndexModel{idx("project_id", "_id"), idx("item_id", "_id")}},
		{s.OrderTasks, []mongo.IndexModel{
			idx("project_id", "_id"), idx("project_id", "operation_id", "_id"), idx("project_id", "item_id"),
			idx("project_id", "assignee_id", "_id"), idx("project_id", "status", "operation_id"),
		}},
		{s.OrderLinks, []mongo.IndexModel{idx("hash")}},
		{s.Roles, []mongo.IndexModel{idx("project_id")}},
		{s.Memberships, []mongo.IndexModel{idx("project_id", "active"), idx("user_id"), idx("role_id")}},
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
