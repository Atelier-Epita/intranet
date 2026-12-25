// Package store holds the events MongoDB collections and indexes.
package store

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// Service is the service name used in events and audit records.
const Service = "events"

// Store gives access to the events database.
type Store struct {
	*docstore.Store
	Events *eventstore.Store

	// Calendar holds the current state of every event aggregate
	// (the event log itself lives in eventstore.Collection).
	Calendar *mongo.Collection
	Tokens   *mongo.Collection
	Google   *mongo.Collection
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{
		Store: docstore.New(client, db, Service), Events: eventstore.New(client, db, Service),
		Calendar: db.Collection("calendar_events"), Tokens: db.Collection("calendar_tokens"),
		Google: db.Collection("google_events"),
	}
}

// EnsureIndexes creates every index (one per query path).
func (s *Store) EnsureIndexes(ctx context.Context) error {
	idx := mongox.Index
	err := mongox.Indexes{
		s.Calendar: {
			mongox.WhenSet("purge_at"),
			idx("visibility", "first_start"), idx("site_id", "first_start"),
			idx("project_id", "first_start"), idx("created_by", "first_start"),
			idx("last_end"), idx("deleted_at", "_id"),
			idx("site_id", "_id"), idx("project_id", "_id"), idx("created_by", "_id"),
			// Visibility clauses (show as busy, invitations).
			idx("show_as_busy", "first_start"), idx("invitees.user_ids", "first_start"),
			idx("invitees.user_ids", "_id"),
			idx("invitees.role_ids", "first_start"), idx("invitees.project_role_ids", "first_start"),
		},
		s.Tokens: {mongox.Unique("hash")},
	}.Ensure(ctx)
	if err != nil {
		return err
	}
	return s.Events.EnsureIndexes(ctx)
}
