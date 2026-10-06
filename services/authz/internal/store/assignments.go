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
	Source      model.Source
}

func (f AssignmentFilter) bson() bson.D {
	d := bson.D{{Key: "active", Value: true}}
	for k, v := range map[string]string{
		"role_id": f.RoleID, "subject_kind": string(f.SubjectKind), "subject_id": f.SubjectID, "source": string(f.Source),
	} {
		if v != "" {
			d = append(d, bson.E{Key: k, Value: v})
		}
	}
	return d
}

// ActiveAssignment returns the active assignment of a role to a subject.
func (s *Store) ActiveAssignment(ctx context.Context, roleID string, kind model.SubjectKind, id string) (model.Assignment, bool, error) {
	return findOne[model.Assignment](ctx, s.Assignments,
		AssignmentFilter{RoleID: roleID, SubjectKind: kind, SubjectID: id}.bson())
}

// Assignment returns an assignment by ID.
func (s *Store) Assignment(ctx context.Context, id string) (model.Assignment, bool, error) {
	return findOne[model.Assignment](ctx, s.Assignments, bson.D{{Key: "_id", Value: id}})
}

// ListAssignments returns a page of active assignments.
func (s *Store) ListAssignments(ctx context.Context, f AssignmentFilter, after string, limit int) ([]model.Assignment, error) {
	return page[model.Assignment](ctx, s.Assignments, f.bson(), after, limit)
}

// FindAssignments returns every active assignment matching f.
func (s *Store) FindAssignments(ctx context.Context, f AssignmentFilter) ([]model.Assignment, error) {
	return findAll[model.Assignment](ctx, mongox.Primary(s.Assignments), f.bson())
}

// SubjectRoleIDs returns the IDs of the roles actively assigned to a subject.
func (s *Store) SubjectRoleIDs(ctx context.Context, kind model.SubjectKind, id string) ([]string, error) {
	as, err := s.FindAssignments(ctx, AssignmentFilter{SubjectKind: kind, SubjectID: id})
	if err != nil {
		return nil, err
	}
	out := make([]string, len(as))
	for i, a := range as {
		out[i] = a.RoleID
	}
	return out, nil
}
