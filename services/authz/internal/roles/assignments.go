package roles

import (
	"context"
	"fmt"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
)

// MaxBulk bounds the subjects of one bulk request.
const MaxBulk = 200

// Subject identifies a role member.
type Subject struct {
	Kind model.SubjectKind `json:"kind" binding:"required,oneof=user api_key"`
	ID   string            `json:"id" binding:"required,max=128"`
}

// assignmentData is the payload of assignment events.
type assignmentData struct {
	ID          string            `bson:"id" json:"id"`
	RoleID      string            `bson:"role_id" json:"role_id"`
	SubjectKind model.SubjectKind `bson:"subject_kind" json:"subject_kind"`
	SubjectID   string            `bson:"subject_id" json:"subject_id"`
	Source      model.Source      `bson:"source" json:"source"`
}

func (s *Service) saveAssignment(ctx context.Context, a *model.Assignment, event, action string) error {
	v, err := s.st.Events.Save(ctx, eventstore.Commit{
		AggregateType: "assignment", AggregateID: a.ID, ExpectedVersion: a.Version,
		Changes: []eventstore.Change{{Type: "authz.assignment." + event, Data: assignmentData{
			ID: a.ID, RoleID: a.RoleID, SubjectKind: a.SubjectKind, SubjectID: a.SubjectID, Source: a.Source,
		}}},
		State: *a, StateColl: s.st.Assignments,
		Audit: []audit.Record{audit.New(ctx, model.Service, "authz.role."+action, model.AssignmentARN(a.ID).String(), audit.Success).
			WithRef("role_id", a.RoleID).WithRef(string(a.SubjectKind), a.SubjectID)},
	})
	if err != nil {
		return conflict(err)
	}
	a.Version = v
	return nil
}

// checkSubject validates that sub may hold role r.
func (s *Service) checkSubject(ctx context.Context, r model.Role, sub Subject) error {
	if !sub.Kind.Valid() || !ValidID(sub.ID) {
		return problem.Validation(map[string]string{"subjects": "invalid_subject"})
	}
	if sub.Kind != model.SubjectAPIKey {
		return nil
	}
	k, found, err := s.st.Key(ctx, sub.ID)
	switch {
	case err != nil:
		return problem.Internal(err)
	case !found || k.RevokedAt != nil:
		return problem.NotFound("api_key_not_found", "API key not found")
	case k.OwnerKind == principal.OwnerProject && (r.Scope != model.ScopeProject || r.ProjectID != k.OwnerID):
		return problem.Validation(map[string]string{"subjects": "project_key_requires_own_project_role"})
	}
	return nil
}

// Assign assigns a role to subjects; existing assignments are kept as they are.
func (s *Service) Assign(ctx context.Context, roleID string, subjects []Subject, src model.Source) ([]model.Assignment, error) {
	if len(subjects) > MaxBulk {
		return nil, problem.Validation(map[string]string{"subjects": "max"})
	}
	r, err := s.Get(ctx, roleID)
	if err != nil {
		return nil, err
	}
	if src == model.SourceKeycloak && r.Scope != model.ScopeGlobal {
		return nil, problem.Validation(map[string]string{"role": "global_role_only"})
	}
	out := []model.Assignment{}
	for _, sub := range subjects {
		if err := s.checkSubject(ctx, r, sub); err != nil {
			return out, err
		}
		existing, found, err := s.st.ActiveAssignment(ctx, r.ID, sub.Kind, sub.ID)
		if err != nil {
			return out, problem.Internal(err)
		}
		if found {
			out = append(out, existing)
			continue
		}
		a := model.Assignment{
			ID: eventstore.NewID(), RoleID: r.ID, SubjectKind: sub.Kind, SubjectID: sub.ID, Source: src,
			Active: true, CreatedAt: s.now(),
		}
		if err := s.saveAssignment(ctx, &a, "created", "assign"); err != nil {
			return out, err
		}
		s.sync.Apply(ctx, []schema.Tuple{schema.MembershipTuple(r, a.SubjectKind, a.SubjectID)}, nil)
		out = append(out, a)
	}
	return out, nil
}

// remove deactivates one assignment.
func (s *Service) remove(ctx context.Context, r model.Role, a model.Assignment) error {
	now := s.now()
	a.Active, a.RemovedAt = false, &now
	if err := s.saveAssignment(ctx, &a, "removed", "unassign"); err != nil {
		return err
	}
	s.sync.Apply(ctx, nil, []schema.Tuple{schema.MembershipTuple(r, a.SubjectKind, a.SubjectID)})
	return nil
}

// Unassign removes a role from subjects. When src is set, only assignments from that source
// are removed. It returns the number of removed assignments.
func (s *Service) Unassign(ctx context.Context, roleID string, subjects []Subject, src model.Source) (int, error) {
	if len(subjects) > MaxBulk {
		return 0, problem.Validation(map[string]string{"subjects": "max"})
	}
	r, err := s.Get(ctx, roleID)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, sub := range subjects {
		a, found, err := s.st.ActiveAssignment(ctx, r.ID, sub.Kind, sub.ID)
		if err != nil {
			return n, problem.Internal(err)
		}
		if !found || (src != "" && a.Source != src) {
			continue
		}
		if err := s.remove(ctx, r, a); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// RemoveSubject removes every assignment of a subject (erasure, key revocation).
func (s *Service) RemoveSubject(ctx context.Context, kind model.SubjectKind, id string) error {
	as, err := s.st.FindAssignments(ctx, store.AssignmentFilter{SubjectKind: kind, SubjectID: id})
	if err != nil {
		return fmt.Errorf("roles: assignments of subject: %w", err)
	}
	for _, a := range as {
		r, found, err := s.st.Role(ctx, a.RoleID)
		if err != nil {
			return fmt.Errorf("roles: role %s: %w", a.RoleID, err)
		}
		if !found {
			r = model.Role{ID: a.RoleID, Scope: model.ScopeGlobal}
		}
		if err := s.remove(ctx, r, a); err != nil {
			return err
		}
	}
	return nil
}

// Assignments returns a page of active assignments.
func (s *Service) Assignments(ctx context.Context, f store.AssignmentFilter, after string, limit int) ([]model.Assignment, error) {
	as, err := s.st.ListAssignments(ctx, f, after, limit)
	if err != nil {
		return nil, problem.Unavailable("assignment store unavailable").Wrap(err)
	}
	return as, nil
}

// HoldsProjectRole reports whether a subject is actively assigned a role of the project.
func (s *Service) HoldsProjectRole(ctx context.Context, kind model.SubjectKind, id, projectID string) (bool, error) {
	ids, err := s.st.SubjectRoleIDs(ctx, kind, id)
	if err != nil {
		return false, problem.Unavailable("assignment store unavailable").Wrap(err)
	}
	rs, err := s.st.RolesByIDs(ctx, ids)
	if err != nil {
		return false, problem.Unavailable("role store unavailable").Wrap(err)
	}
	for _, r := range rs {
		if r.Scope == model.ScopeProject && r.ProjectID == projectID {
			return true, nil
		}
	}
	return false, nil
}
