package testenv

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/services/projects/internal/clients"
	"github.com/Atelier-Epita/intranet/services/projects/internal/production"
)

// Roles fakes the authz project roles API (project.RoleAdmin).
type Roles struct {
	roles map[string]clients.Role
	// Assigned lists the users assigned per role.
	Assigned map[string][]string
	// Deleted lists the deleted role IDs.
	Deleted []string
	// Revoked lists the projects whose API keys were revoked.
	Revoked []string
	// Fail makes every call fail with a dependency error; Calls counts calls.
	Fail  bool
	Calls int
}

func newRoles() *Roles {
	return &Roles{roles: map[string]clients.Role{}, Assigned: map[string][]string{}}
}

func (r *Roles) call() error {
	r.Calls++
	if r.Fail {
		return problem.Unavailable("authorization service unavailable")
	}
	return nil
}

// Add registers a role directly (e.g. a global role or a role created by a user).
func (r *Roles) Add(role clients.Role) { r.roles[role.ID] = role }

// ProjectRoles returns the roles of a project.
func (r *Roles) ProjectRoles(_ context.Context, _, projectID string) ([]clients.Role, error) {
	var out []clients.Role
	for _, ro := range r.roles {
		if ro.ProjectID == projectID {
			out = append(out, ro)
		}
	}
	return out, r.call()
}

// CreateProjectRole adds a role.
func (r *Roles) CreateProjectRole(_ context.Context, _, projectID string, in clients.RoleInput) (clients.Role, error) {
	if err := r.call(); err != nil {
		return clients.Role{}, err
	}
	ro := clients.Role{ID: ids.New(), Name: in.Name, Scope: "project", ProjectID: projectID, Grants: in.Grants}
	r.Add(ro)
	return ro, nil
}

// AssignProjectRole records the assigned users.
func (r *Roles) AssignProjectRole(_ context.Context, _, _, roleID string, userIDs []string) error {
	if err := r.call(); err != nil {
		return err
	}
	r.Assigned[roleID] = append(r.Assigned[roleID], userIDs...)
	return nil
}

// DeleteProjectRole removes a role.
func (r *Roles) DeleteProjectRole(ctx context.Context, _, _, roleID string) error {
	if _, err := r.Role(ctx, roleID); err != nil {
		return err
	}
	delete(r.roles, roleID)
	r.Deleted = append(r.Deleted, roleID)
	return nil
}

// RevokeProjectKeys records the project.
func (r *Roles) RevokeProjectKeys(_ context.Context, _, projectID string) error {
	if err := r.call(); err != nil {
		return err
	}
	r.Revoked = append(r.Revoked, projectID)
	return nil
}

// Role returns a role.
func (r *Roles) Role(_ context.Context, roleID string) (clients.Role, error) {
	if err := r.call(); err != nil {
		return clients.Role{}, err
	}
	ro, ok := r.roles[roleID]
	if !ok {
		return ro, svcclient.ErrNotFound
	}
	return ro, nil
}

// Named returns the role of a project with the given name.
func (r *Roles) Named(projectID, name string) (clients.Role, bool) {
	roles, _ := r.ProjectRoles(context.Background(), "", projectID)
	i := slices.IndexFunc(roles, func(ro clients.Role) bool { return ro.Name == name })
	if i < 0 {
		return clients.Role{}, false
	}
	return roles[i], true
}

// Inventory fakes the inventory costs endpoint.
type Inventory struct {
	Costs clients.Costs
	Err   error
	// Token is the principal token last forwarded.
	Token string
}

// ProjectCosts implements work.Inventory.
func (i *Inventory) ProjectCosts(ctx context.Context, projectID string) (clients.Costs, error) {
	i.Token = principal.TokenFromContext(ctx)
	c := i.Costs
	c.ProjectID = projectID
	return c, i.Err
}

// Sales fakes the plans and the legacy production of sales (production.LegacySales).
type Sales struct {
	Plans map[string]production.Plan
	// Err fails the plans, LegacyErr the legacy pages.
	Err, LegacyErr error
	// During runs while a plan is read.
	During func()
	// Collections holds the legacy documents, in ID order; pages hold PageSize of them.
	Collections map[string][]any
	PageSize    int
	// Pages counts the legacy pages read.
	Pages int
}

// Plan implements production.Sales.
func (s *Sales) Plan(_ context.Context, orderID string) (production.Plan, error) {
	if s.During != nil {
		s.During()
	}
	p, ok := s.Plans[orderID]
	if s.Err == nil && !ok {
		return p, problem.NotFound("order_not_found", "the order of the project does not exist")
	}
	p.Lines = slices.Clone(p.Lines)
	return p, s.Err
}

// Legacy implements production.LegacySales.
func (s *Sales) Legacy(_ context.Context, collection, after string, _ int) ([]json.RawMessage, string, error) {
	if s.LegacyErr != nil {
		return nil, "", s.LegacyErr
	}
	s.Pages++
	docs, from := s.Collections[collection], 0
	if after != "" {
		from, _ = strconv.Atoi(after)
	}
	to := min(from+s.PageSize, len(docs))
	out := []json.RawMessage{}
	for _, d := range docs[from:to] {
		raw, err := json.Marshal(d)
		if err != nil {
			return nil, "", err
		}
		out = append(out, raw)
	}
	if to == len(docs) {
		return out, "", nil
	}
	return out, strconv.Itoa(to), nil
}
