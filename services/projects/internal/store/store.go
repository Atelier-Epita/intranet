// Package store holds the projects MongoDB collections and indexes.
package store

import (
	"context"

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
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{
		Store: docstore.New(client, db, Service), Events: eventstore.New(client, db, Service),
		Projects: db.Collection("projects"), Needs: db.Collection("needs"), Products: db.Collection("products"),
		Costs: db.Collection("cost_entries"), Roles: db.Collection("project_roles"),
		Memberships: db.Collection("memberships"),
	}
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
	}.Ensure(ctx)
	if err != nil {
		return err
	}
	return s.Events.EnsureIndexes(ctx)
}
