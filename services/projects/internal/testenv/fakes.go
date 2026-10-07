package testenv

import (
	"context"
	"slices"
	"sync"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/clients"
)

// Roles fakes the authz project roles API.
type Roles struct {
	mu    sync.Mutex
	roles map[string]clients.Role
	// Assigned lists the users assigned per role.
	Assigned map[string][]string
	// Deleted lists the deleted role IDs.
	Deleted []string
	// Fail makes every call fail with a dependency error; Calls counts calls.
	Fail  bool
	Calls int
}

// NewRoles returns an empty fake.
func NewRoles() *Roles {
	return &Roles{roles: map[string]clients.Role{}, Assigned: map[string][]string{}}
}

func (r *Roles) enter() error {
	r.mu.Lock()
	r.Calls++
	if r.Fail {
		r.mu.Unlock()
		return problem.Unavailable("authorization service unavailable")
	}
	return nil
}

// Add registers a role directly (e.g. a global role or a role created by a user).
func (r *Roles) Add(role clients.Role) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.roles[role.ID] = role
}

// ProjectRoles implements project.RoleAdmin.
func (r *Roles) ProjectRoles(_ context.Context, _, projectID string) ([]clients.Role, error) {
	if err := r.enter(); err != nil {
		return nil, err
	}
	defer r.mu.Unlock()
	var out []clients.Role
	for _, ro := range r.roles {
		if ro.ProjectID == projectID {
			out = append(out, ro)
		}
	}
	return out, nil
}

// CreateProjectRole implements project.RoleAdmin.
func (r *Roles) CreateProjectRole(_ context.Context, _, projectID string, in clients.RoleInput) (clients.Role, error) {
	if err := r.enter(); err != nil {
		return clients.Role{}, err
	}
	defer r.mu.Unlock()
	ro := clients.Role{ID: ids.New(), Name: in.Name, Scope: "project", ProjectID: projectID, Grants: in.Grants}
	r.roles[ro.ID] = ro
	return ro, nil
}

// AssignProjectRole implements project.RoleAdmin.
func (r *Roles) AssignProjectRole(_ context.Context, _, _, roleID string, userIDs []string) error {
	if err := r.enter(); err != nil {
		return err
	}
	defer r.mu.Unlock()
	for _, u := range userIDs {
		if !slices.Contains(r.Assigned[roleID], u) {
			r.Assigned[roleID] = append(r.Assigned[roleID], u)
		}
	}
	return nil
}

// DeleteProjectRole implements project.RoleAdmin.
func (r *Roles) DeleteProjectRole(_ context.Context, _, _, roleID string) error {
	if err := r.enter(); err != nil {
		return err
	}
	defer r.mu.Unlock()
	if _, ok := r.roles[roleID]; !ok {
		return clients.ErrNotFound
	}
	delete(r.roles, roleID)
	r.Deleted = append(r.Deleted, roleID)
	return nil
}

// Role implements project.RoleAdmin.
func (r *Roles) Role(_ context.Context, roleID string) (clients.Role, error) {
	if err := r.enter(); err != nil {
		return clients.Role{}, err
	}
	defer r.mu.Unlock()
	ro, ok := r.roles[roleID]
	if !ok {
		return ro, clients.ErrNotFound
	}
	return ro, nil
}

// Named returns the role of a project with the given name.
func (r *Roles) Named(projectID, name string) (clients.Role, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, ro := range r.roles {
		if ro.ProjectID == projectID && ro.Name == name {
			return ro, true
		}
	}
	return clients.Role{}, false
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

// Authz is a fake authorizer granting scopes per user and permission.
type Authz struct {
	mu     sync.Mutex
	grants map[string]map[string]authzclient.Scope
	// Fail makes every call fail with a dependency error.
	Fail bool
}

// NewAuthz returns a fake with no grants.
func NewAuthz() *Authz { return &Authz{grants: map[string]map[string]authzclient.Scope{}} }

// Grant gives perm on scope to user ("*" for everyone).
func (a *Authz) Grant(user, perm string, scope authzclient.Scope) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.grants[user] == nil {
		a.grants[user] = map[string]authzclient.Scope{}
	}
	a.grants[user][perm] = scope
}

func (a *Authz) scope(ctx context.Context, perm string) (authzclient.Scope, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	id := principal.FromContext(ctx).ID
	if s, ok := a.grants[id][perm]; ok {
		return s, true
	}
	s, ok := a.grants["*"][perm]
	return s, ok
}

func elevated(perm string) bool { return perm == "projects.project.read_all" }

// Check implements api.Authorizer.
func (a *Authz) Check(ctx context.Context, perm string, target arn.ARN, _ ...arn.ARN) error {
	p := principal.FromContext(ctx)
	switch {
	case a.Fail:
		return problem.Unavailable("authorization service unavailable")
	case !p.Authenticated():
		return problem.Unauthorized("authentication required")
	}
	s, ok := a.scope(ctx, perm)
	if !ok || !covers(s, target) {
		return problem.Forbidden("permission denied")
	}
	if elevated(perm) && !p.AdminMode {
		return problem.Forbidden("admin mode is required").WithCode("admin_mode_required")
	}
	return nil
}

// Lookup implements api.Authorizer.
func (a *Authz) Lookup(ctx context.Context, perm string) (authzclient.Scope, error) {
	if a.Fail {
		return authzclient.Scope{}, problem.Unavailable("authorization service unavailable")
	}
	s, _ := a.scope(ctx, perm)
	if elevated(perm) && !principal.FromContext(ctx).AdminMode {
		return authzclient.Scope{}, nil
	}
	return s, nil
}

func covers(s authzclient.Scope, target arn.ARN) bool {
	id := target.Leaf().ID
	return s.All || slices.Contains(s.Sites, target.Site) || slices.Contains(s.Projects, id) || slices.Contains(s.IDs, id)
}
