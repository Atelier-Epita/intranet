// Package store persists roles, assignments, API keys, login history, settings and second factors
// in MongoDB.
package store

import (
	"context"
	"log/slog"
	"sync"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// Store gives access to the authz collections.
type Store struct {
	*docstore.Store
	Events      *eventstore.Store
	Roles       *mongo.Collection
	Assignments *mongo.Collection
	Keys        *mongo.Collection
	Logins      *mongo.Collection
	// Settings holds the organization, the import watermarks and the suspended key owners.
	Settings    *mongo.Collection
	Sites       *mongo.Collection
	Factors     *mongo.Collection
	Ceremonies  *mongo.Collection
	MFAFailures *mongo.Collection

	// Log defaults to slog.Default.
	Log *slog.Logger

	// projectSites caches ProjectSite: the site of a project never changes. Only projects with roles have
	// an entry, "" when their site is unknown.
	projectSites sync.Map
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{
		Store: docstore.New(client, db, model.Service), Events: eventstore.New(client, db, model.Service),
		Roles: db.Collection("roles"), Assignments: db.Collection("assignments"), Keys: db.Collection("api_keys"),
		Logins: db.Collection("logins"), Settings: db.Collection("settings"), Sites: db.Collection("sites"),
		Factors: db.Collection("mfa_factors"), Ceremonies: db.Collection("mfa_ceremonies"),
		MFAFailures: db.Collection("mfa_failures"), Log: slog.Default(),
	}
}

// EnsureIndexes creates every index.
func (s *Store) EnsureIndexes(ctx context.Context) error {
	if err := s.Events.EnsureIndexes(ctx); err != nil {
		return err
	}
	idx, unique := mongox.Index, mongox.Unique
	activeAssignment := unique("role_id", "subject_kind", "subject_id")
	activeAssignment.Options.SetPartialFilterExpression(bson.D{{Key: "active", Value: true}})
	credential := unique("credential_id")
	credential.Options.SetPartialFilterExpression(bson.D{{Key: "credential_id", Value: bson.D{{Key: "$type", Value: "string"}}}})
	return mongox.Indexes{
		s.Roles:       {idx("name", "project_id"), idx("scope", "project_id", "_id"), idx("keycloak_role")},
		s.Assignments: {activeAssignment, idx("subject_kind", "subject_id", "active"), idx("role_id", "active", "_id")},
		s.Keys:        {unique("prefix"), idx("owner_kind", "owner_id", "_id")},
		s.Logins:      {unique("event_id"), idx("user_id", "_id"), idx("time")},
		s.Factors:     {idx("user_id", "pending", "_id"), credential, expiring("pending_until", 0)},
		s.Ceremonies:  {expiring("expires_at", 0)},
		s.MFAFailures: {idx("user_id", "at"), expiring("at", int32(MFAFailureWindow.Seconds()))},
	}.Ensure(ctx)
}

// expiring returns a TTL index deleting documents some seconds after the time in key.
func expiring(key string, after int32) mongo.IndexModel {
	return mongo.IndexModel{Keys: bson.D{{Key: key, Value: 1}}, Options: options.Index().SetExpireAfterSeconds(after)}
}
