package testenv

import (
	"context"
	"slices"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/services/projects/internal/clients"
)

// Roles fakes the authz project roles API (project.RoleAdmin).
type Roles struct {
	roles map[string]clients.Role
	// Assigned lists the users assigned per role.
	Assigned map[string][]string
	// Deleted lists the deleted role IDs.
	Deleted []string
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
