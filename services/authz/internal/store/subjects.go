package store

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// RolesGranting returns the non-deleted roles with at least one grant of permission.
func (s *Store) RolesGranting(ctx context.Context, permission string) ([]model.Role, error) {
	return findAll[model.Role](ctx, mongox.Primary(s.Roles),
		mongox.NotDeleted(bson.D{{Key: "grants.permission", Value: permission}}))
}

// RoleUserIDs returns the distinct users actively assigned to any of the roles.
func (s *Store) RoleUserIDs(ctx context.Context, roleIDs []string) ([]string, error) {
	if len(roleIDs) == 0 {
		return nil, nil
	}
	as, err := findAll[model.Assignment](ctx, mongox.Primary(s.Assignments), bson.D{
		{Key: "active", Value: true}, {Key: "subject_kind", Value: model.SubjectUser},
		{Key: "role_id", Value: bson.D{{Key: "$in", Value: roleIDs}}},
	})
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, a := range as {
		if !seen[a.SubjectID] {
			seen[a.SubjectID] = true
			out = append(out, a.SubjectID)
		}
	}
	return out, nil
}
