package store

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// AssignmentFilter narrows assignment listings; only active assignments are returned.
type AssignmentFilter struct {
	RoleID      string
	SubjectKind model.SubjectKind
	SubjectID   string
}

func (f AssignmentFilter) bson() bson.D {
	d := bson.D{{Key: "active", Value: true}}
	for k, v := range map[string]string{
		"role_id": f.RoleID, "subject_kind": string(f.SubjectKind), "subject_id": f.SubjectID,
	} {
		if v != "" {
			d = append(d, bson.E{Key: k, Value: v})
		}
	}
	return d
}

// ActiveAssignment returns the active assignment of a role to a subject.
func (s *Store) ActiveAssignment(ctx context.Context, roleID string, kind model.SubjectKind, id string) (model.Assignment, bool, error) {
	return mongox.Get[model.Assignment](ctx, s.Assignments,
		AssignmentFilter{RoleID: roleID, SubjectKind: kind, SubjectID: id}.bson())
}

// ListAssignments returns a page of active assignments.
func (s *Store) ListAssignments(ctx context.Context, f AssignmentFilter, after string, limit int) ([]model.Assignment, error) {
	return mongox.Page[model.Assignment](ctx, s.Assignments, f.bson(), after, limit)
}

// FindAssignments returns every active assignment matching f.
func (s *Store) FindAssignments(ctx context.Context, f AssignmentFilter) ([]model.Assignment, error) {
	return mongox.Find[model.Assignment](ctx, mongox.Primary(s.Assignments), f.bson())
}

// SubjectRoles returns the non-deleted roles actively assigned to a subject.
func (s *Store) SubjectRoles(ctx context.Context, kind model.SubjectKind, id string) ([]model.Role, error) {
	as, err := s.FindAssignments(ctx, AssignmentFilter{SubjectKind: kind, SubjectID: id})
	if err != nil || len(as) == 0 {
		return nil, err
	}
	ids := make([]string, len(as))
	for i, a := range as {
		ids[i] = a.RoleID
	}
	return mongox.Find[model.Role](ctx, mongox.Primary(s.Roles),
		mongox.NotDeleted(bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: ids}}}}))
}
