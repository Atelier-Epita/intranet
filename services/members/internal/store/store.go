// Package store holds the members MongoDB collections and indexes.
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
const Service = "members"

// Store gives access to the members database.
type Store struct {
	*docstore.Store
	Events *eventstore.Store
	// EventLog is the collection of Events, only written to remove personal data.
	EventLog *mongo.Collection

	Members       *mongo.Collection
	Provisionings *mongo.Collection
	Statuses      *mongo.Collection
	Terms         *mongo.Collection
	Mandates      *mongo.Collection
	TrainingTypes *mongo.Collection
	Validations   *mongo.Collection
	RoleHistory   *mongo.Collection

	Documents          *mongo.Collection
	DocumentVersions   *mongo.Collection
	DocumentSignatures *mongo.Collection
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{
		Store: docstore.New(client, db, Service), Events: eventstore.New(client, db, Service),
		EventLog: db.Collection(eventstore.Collection),
		Members:  db.Collection("members"), Provisionings: db.Collection("provisionings"),
		Statuses: db.Collection("statuses"), Terms: db.Collection("membership_terms"),
		Mandates: db.Collection("mandates"), TrainingTypes: db.Collection("training_types"),
		Validations: db.Collection("training_validations"), RoleHistory: db.Collection("role_history"),
		Documents: db.Collection("documents"), DocumentVersions: db.Collection("document_versions"),
		DocumentSignatures: db.Collection("document_signatures"),
	}
}

// EnsureIndexes creates every index (one per query path).
func (s *Store) EnsureIndexes(ctx context.Context) error {
	idx, unique := mongox.Index, mongox.Unique
	email := unique("workspace_email")
	email.Options.SetPartialFilterExpression(bson.D{{Key: "workspace_email", Value: bson.D{{Key: "$exists", Value: true}}}})
	indexes := mongox.Indexes{
		s.Members: {email, mongox.WhenSet("purge_at"), idx("search_terms", "_id"), idx("status", "_id"),
			idx("poles", "_id"), idx("site_ids", "_id"), idx("deleted_at", "_id")},
		s.Provisionings:      {unique("workspace_email")},
		s.Statuses:           {unique("key")},
		s.Terms:              {unique("member_id", "year"), idx("year", "_id")},
		s.Mandates:           {idx("member_id", "_id")},
		s.TrainingTypes:      {idx("deleted_at", "_id")},
		s.Validations:        {unique("member_id", "training_id"), idx("expires_at", "_id")},
		s.RoleHistory:        {idx("member_id", "at")},
		s.DocumentVersions:   {unique("document_id", "number"), idx("document_id", "_id")},
		s.DocumentSignatures: {unique("member_id", "document_id", "version"), idx("document_id", "status", "version")},
	}
	if err := indexes.Ensure(ctx); err != nil {
		return err
	}
	return s.Events.EnsureIndexes(ctx)
}
