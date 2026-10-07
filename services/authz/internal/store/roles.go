package store

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// RoleFilter narrows role listings.
type RoleFilter struct {
	Scope     model.RoleScope
	ProjectID string
}

func (f RoleFilter) bson() bson.D {
	d := mongox.NotDeleted(bson.D{})
	if f.Scope != "" {
		d = append(d, bson.E{Key: "scope", Value: f.Scope})
	}
	if f.ProjectID != "" {
		d = append(d, bson.E{Key: "project_id", Value: f.ProjectID})
	}
	return d
}

// Role returns a non-deleted role.
func (s *Store) Role(ctx context.Context, id string) (model.Role, bool, error) {
	return findOne[model.Role](ctx, s.Roles, mongox.NotDeleted(bson.D{{Key: "_id", Value: id}}))
}

// RoleByName returns the non-deleted role with name in the project (empty for global roles).
func (s *Store) RoleByName(ctx context.Context, name, projectID string) (model.Role, bool, error) {
	f := bson.D{{Key: "name", Value: name}}
	if projectID == "" {
		f = append(f, bson.E{Key: "scope", Value: model.ScopeGlobal})
	} else {
		f = append(f, bson.E{Key: "project_id", Value: projectID})
	}
	return findOne[model.Role](ctx, s.Roles, mongox.NotDeleted(f))
}

// ListRoles returns a page of roles.
func (s *Store) ListRoles(ctx context.Context, f RoleFilter, after string, limit int) ([]model.Role, error) {
	return page[model.Role](ctx, s.Roles, f.bson(), after, limit)
}

// RolesByIDs returns the non-deleted roles among ids.
func (s *Store) RolesByIDs(ctx context.Context, ids []string) ([]model.Role, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	return findAll[model.Role](ctx, mongox.Primary(s.Roles),
		mongox.NotDeleted(bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: ids}}}}))
}

// AllRoles returns every non-deleted role.
func (s *Store) AllRoles(ctx context.Context) ([]model.Role, error) {
	return findAll[model.Role](ctx, mongox.Primary(s.Roles), RoleFilter{}.bson())
}

// MappedRoles returns the global roles mapped to a Keycloak role.
func (s *Store) MappedRoles(ctx context.Context) ([]model.Role, error) {
	return findAll[model.Role](ctx, mongox.Primary(s.Roles), mongox.NotDeleted(bson.D{
		{Key: "scope", Value: model.ScopeGlobal}, {Key: "keycloak_role", Value: bson.D{{Key: "$gt", Value: ""}}},
	}))
}
