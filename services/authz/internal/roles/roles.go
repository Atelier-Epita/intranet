// Package roles implements the role, grant and assignment commands.
package roles

import (
	"context"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
)

// Syncer propagates tuple changes to Permify.
type Syncer interface {
	Apply(ctx context.Context, add, del []schema.Tuple)
}

// Service runs role commands.
type Service struct {
	st   *store.Store
	sync Syncer
	now  func() time.Time
}

// New returns a role service.
func New(st *store.Store, sync Syncer) *Service {
	return &Service{st: st, sync: sync, now: func() time.Time { return time.Now().UTC() }}
}

// roleData is the payload of role events.
type roleData struct {
	ID           string          `bson:"id" json:"id"`
	Name         string          `bson:"name" json:"name"`
	Scope        model.RoleScope `bson:"scope" json:"scope"`
	ProjectID    string          `bson:"project_id,omitempty" json:"project_id,omitempty"`
	KeycloakRole string          `bson:"keycloak_role,omitempty" json:"keycloak_role,omitempty"`
	Grants       []model.Grant   `bson:"grants" json:"grants"`
}

func dataOf(r model.Role) roleData {
	return roleData{ID: r.ID, Name: r.Name, Scope: r.Scope, ProjectID: r.ProjectID, KeycloakRole: r.KeycloakRole, Grants: r.Grants}
}

// save commits one role event with its audit record.
func (s *Service) save(ctx context.Context, r *model.Role, event, action string) error {
	v, err := s.st.Events.Save(ctx, eventstore.Commit{
		AggregateType: "role", AggregateID: r.ID, ExpectedVersion: r.Version,
		Changes: []eventstore.Change{{Type: "authz.role." + event, Data: dataOf(*r)}},
		State:   *r, StateColl: s.st.Roles,
		Audit: []audit.Record{audit.New(ctx, model.Service, "authz.role."+action, r.ARN().String(), audit.Success).
			WithRef("project_id", r.ProjectID)},
	})
	if err != nil {
		return conflict(err)
	}
	r.Version = v
	return nil
}

// Get returns a role.
func (s *Service) Get(ctx context.Context, id string) (model.Role, error) {
	r, found, err := s.st.Role(ctx, id)
	switch {
	case err != nil:
		return r, problem.Internal(err)
	case !found:
		return r, notFound()
	}
	return r, nil
}

func (s *Service) checkName(ctx context.Context, name, projectID, self string) error {
	other, found, err := s.st.RoleByName(ctx, name, projectID)
	if err != nil {
		return problem.Internal(err)
	}
	if found && other.ID != self {
		return problem.Conflict("role_name_taken", "a role with this name already exists")
	}
	return nil
}

// Create creates a role. system marks seeded roles, which cannot be deleted.
func (s *Service) Create(ctx context.Context, in Input, system bool) (model.Role, error) {
	if err := in.normalize(); err != nil {
		return model.Role{}, err
	}
	if err := s.checkName(ctx, in.Name, in.ProjectID, ""); err != nil {
		return model.Role{}, err
	}
	now := s.now()
	r := model.Role{
		ID: eventstore.NewID(), Name: in.Name, Description: in.Description, Scope: in.Scope, ProjectID: in.ProjectID,
		KeycloakRole: in.KeycloakRole, System: system, Grants: nonNil(in.Grants), CreatedAt: now, UpdatedAt: now,
	}
	if err := s.save(ctx, &r, "created", "create"); err != nil {
		return model.Role{}, err
	}
	s.sync.Apply(ctx, schema.RoleTuples(r), nil)
	return r, nil
}

func nonNil(g []model.Grant) []model.Grant {
	if g == nil {
		return []model.Grant{}
	}
	return g
}

// Patch holds optional role changes.
type Patch struct {
	Name         *string `json:"name" binding:"omitempty,min=1,max=100"`
	Description  *string `json:"description" binding:"omitempty,max=1000"`
	KeycloakRole *string `json:"keycloak_role" binding:"omitempty,max=100"`
}

// Update changes the role name, description or Keycloak mapping.
func (s *Service) Update(ctx context.Context, id string, p Patch) (model.Role, error) {
	r, err := s.Get(ctx, id)
	if err != nil {
		return r, err
	}
	in := Input{Name: r.Name, Description: r.Description, Scope: r.Scope, ProjectID: r.ProjectID, KeycloakRole: r.KeycloakRole}
	if p.Name != nil {
		in.Name = *p.Name
	}
	if p.Description != nil {
		in.Description = *p.Description
	}
	if p.KeycloakRole != nil {
		in.KeycloakRole = *p.KeycloakRole
	}
	if err := in.normalize(); err != nil {
		return r, err
	}
	if err := s.checkName(ctx, in.Name, r.ProjectID, r.ID); err != nil {
		return r, err
	}
	r.Name, r.Description, r.KeycloakRole, r.UpdatedAt = in.Name, in.Description, in.KeycloakRole, s.now()
	return r, s.save(ctx, &r, "updated", "update")
}

// ReplaceGrants replaces every grant of a role.
func (s *Service) ReplaceGrants(ctx context.Context, id string, grants []model.Grant) (model.Role, error) {
	r, err := s.Get(ctx, id)
	if err != nil {
		return r, err
	}
	if err := ValidateGrants(grants, r.ProjectID); err != nil {
		return r, err
	}
	before := schema.RoleTuples(r)
	r.Grants, r.UpdatedAt = nonNil(grants), s.now()
	if err := s.save(ctx, &r, "grants_replaced", "update"); err != nil {
		return r, err
	}
	add, del := schema.Diff(before, schema.RoleTuples(r))
	s.sync.Apply(ctx, add, del)
	return r, nil
}

// Delete removes a role and its assignments. System roles cannot be deleted.
func (s *Service) Delete(ctx context.Context, id string) error {
	r, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	if r.System {
		return problem.Conflict("system_role", "seeded roles cannot be deleted")
	}
	as, err := s.st.FindAssignments(ctx, store.AssignmentFilter{RoleID: id})
	if err != nil {
		return problem.Internal(err)
	}
	for _, a := range as {
		if err := s.remove(ctx, r, a); err != nil {
			return err
		}
	}
	now := s.now()
	r.DeletedAt, r.UpdatedAt = &now, now
	if err := s.save(ctx, &r, "deleted", "delete"); err != nil {
		return err
	}
	s.sync.Apply(ctx, nil, schema.RoleTuples(r))
	return nil
}

// List returns a page of roles.
func (s *Service) List(ctx context.Context, f store.RoleFilter, after string, limit int) ([]model.Role, error) {
	rs, err := s.st.ListRoles(ctx, f, after, limit)
	if err != nil {
		return nil, problem.Unavailable("role store unavailable").Wrap(err)
	}
	return rs, nil
}
