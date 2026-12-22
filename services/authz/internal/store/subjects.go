package store

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// RolesGranting returns the non-deleted roles with at least one grant of permission.
func (s *Store) RolesGranting(ctx context.Context, permission string) ([]model.Role, error) {
	return mongox.Find[model.Role](ctx, mongox.Primary(s.Roles),
		mongox.NotDeleted(bson.D{{Key: "grants.permission", Value: permission}}))
}

// RoleUserIDs returns the distinct users actively assigned to any of the roles.
func (s *Store) RoleUserIDs(ctx context.Context, roleIDs []string) ([]string, error) {
	var out []string
	err := mongox.Primary(s.Assignments).Distinct(ctx, "subject_id", bson.D{
		{Key: "active", Value: true}, {Key: "subject_kind", Value: model.SubjectUser},
		{Key: "role_id", Value: bson.D{{Key: "$in", Value: roleIDs}}},
	}).Decode(&out)
	return out, err
}
