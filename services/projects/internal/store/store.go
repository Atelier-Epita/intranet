// Package store holds the projects MongoDB collections and indexes.
package store

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// Service is the service name used in events and audit records.
const Service = "projects"

// Store gives access to the projects database.
type Store struct {
	*docstore.Store
	Events *eventstore.Store

	// Projects holds the current state of every project aggregate.
	Projects *mongo.Collection
	Needs    *mongo.Collection
	Products *mongo.Collection
	Costs    *mongo.Collection
	// Roles maps authz project role IDs to their project.
	Roles *mongo.Collection
	// Memberships mirrors the authz assignments of project roles to users.
	Memberships *mongo.Collection
	// Presets holds the project presets.
	Presets *mongo.Collection
	// Items, Tasks, ItemEvents and Designs hold the production of the projects; Production holds one
	// document per project: the order it comes from, its lines and the counter of its changes.
	Items      *mongo.Collection
	Tasks      *mongo.Collection
	ItemEvents *mongo.Collection
	Designs    *mongo.Collection
	Production *mongo.Collection
	// Markers records the one-off work already done (seeds, imports).
	Markers *mongo.Collection
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{
		Store: docstore.New(client, db, Service), Events: eventstore.New(client, db, Service),
		Projects: db.Collection("projects"), Needs: db.Collection("needs"), Products: db.Collection("products"),
		Costs: db.Collection("cost_entries"), Roles: db.Collection("project_roles"),
		Memberships: db.Collection("memberships"), Presets: db.Collection("project_presets"),
		Items: db.Collection("production_items"), Tasks: db.Collection("production_tasks"),
		ItemEvents: db.Collection("production_events"), Designs: db.Collection("production_designs"),
		Production: db.Collection("production"), Markers: db.Collection("markers"),
	}
}

// uniqueWhen is a unique index on key applied to the documents where on has the given value, or is
// set when value is nil.
func uniqueWhen(key, on string, value any) mongo.IndexModel {
	if value == nil {
		value = bson.D{{Key: "$exists", Value: true}}
	}
	m := mongox.Unique(key)
	m.Options.SetPartialFilterExpression(bson.D{{Key: on, Value: value}})
	return m
}

// EnsureIndexes creates every index (one per query path).
func (s *Store) EnsureIndexes(ctx context.Context) error {
	idx := mongox.Index
	err := mongox.Indexes{
		s.Projects: {
			mongox.WhenSet("purge_at"), idx("deleted_at", "_id"), idx("site_id", "_id"), idx("status", "_id"),
			idx("member_ids", "_id"), idx("owner_id", "_id"), idx("tags", "_id"), idx("search_terms", "_id"),
			idx("customer_id", "_id"), idx("roles.state", "roles.next_attempt_at"),
		},
		s.Needs:       {idx("project_id", "_id"), idx("project_id", "status", "_id")},
		s.Products:    {idx("project_id", "_id")},
		s.Costs:       {idx("project_id", "_id")},
		s.Roles:       {idx("project_id")},
		s.Memberships: {idx("project_id", "active"), idx("user_id"), idx("role_id")},
		s.Presets:     {uniqueWhen("purpose", "is_default", true)},
		s.Items: {
			// The slot is the place of an item in the order: two syncs cannot fill it twice.
			uniqueWhen("code", "code", nil), uniqueWhen("slot", "slot", nil),
			idx("project_id", "_id"), idx("project_id", "line_id", "_id"), idx("project_id", "search_terms"),
			mongox.WhenSet("parent_id"), mongox.WhenSet("host_id"), mongox.WhenSet("unit_id"), mongox.WhenSet("importing"),
		},
		s.Tasks: {
			idx("project_id", "_id"), idx("item_id", "position"), idx("project_id", "assignee_id", "status"), idx("assignee_id", "_id"),
			mongox.WhenSet("importing"),
		},
		s.ItemEvents: {idx("item_id", "_id"), idx("project_id", "_id")},
		s.Designs:    {idx("project_id", "asset_id")},
		s.Production: {mongox.WhenSet("order_id")},
	}.Ensure(ctx)
	if err != nil {
		return err
	}
	return s.Events.EnsureIndexes(ctx)
}
