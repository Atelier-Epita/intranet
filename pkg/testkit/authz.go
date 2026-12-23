package testkit

import (
	"context"
	"slices"
	"strings"
	"sync"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Authz is an authzclient.Authorizer denying everything but the scopes granted per principal ID
// and permission.
type Authz struct {
	// Covers tells whether a scope includes a target; the default is Covers.
	Covers func(s authzclient.Scope, target arn.ARN, parents []arn.ARN) bool
	// Typed refuses, as authz does, a permission checked on a resource of another type.
	Typed bool
	// Fail makes every call fail as when authz is down.
	Fail bool

	mu       sync.Mutex
	elevated []string
	grants   map[[2]string]authzclient.Scope
	checks   []string
}

// NewAuthz returns a fake without grants; the elevated permissions also need admin mode.
func NewAuthz(elevated ...string) *Authz {
	return &Authz{Covers: Covers, elevated: elevated, grants: map[[2]string]authzclient.Scope{}}
}

// Grant gives perm on scope to a principal ID ("*" for everyone).
func (a *Authz) Grant(id, perm string, scope authzclient.Scope) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.grants[[2]string{id, perm}] = scope
}

// Checks lists the "permission target" pairs checked so far.
func (a *Authz) Checks() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.checks)
}

func (a *Authz) scope(id, perm string) (authzclient.Scope, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if s, ok := a.grants[[2]string{id, perm}]; ok {
		return s, true
	}
	s, ok := a.grants[[2]string{"*", perm}]
	return s, ok
}

// Check implements authzclient.Authorizer.
func (a *Authz) Check(ctx context.Context, perm string, target arn.ARN, parents ...arn.ARN) error {
	a.mu.Lock()
	a.checks = append(a.checks, perm+" "+target.String())
	a.mu.Unlock()
	p := principal.FromContext(ctx)
	switch {
	case a.Fail:
		return problem.Unavailable("authorization service unavailable")
	case !p.Authenticated():
		return problem.Unauthorized("authentication required")
	}
	if s, ok := a.scope(p.ID, perm); !ok || a.Typed && !applies(perm, target) || !a.Covers(s, target, parents) {
		return problem.Forbidden("permission denied")
	}
	if slices.Contains(a.elevated, perm) && !p.AdminMode {
		return problem.Forbidden("admin mode is required").WithCode("admin_mode_required")
	}
	return nil
}

// applies reports whether authz can check perm on target: a collection, a site, the organisation, a
// project, or a resource of the type of the permission.
func applies(perm string, target arn.ARN) bool {
	leaf := target.Leaf()
	switch {
	case leaf.ID == arn.Wildcard, target.Service == "settings", target.Service == "projects" && leaf.Type == "project":
		return true
	}
	return strings.HasPrefix(perm, target.Service+"."+leaf.Type+".")
}

// Lookup implements authzclient.Authorizer.
func (a *Authz) Lookup(ctx context.Context, perm string) (authzclient.Scope, error) {
	if a.Fail {
		return authzclient.Scope{}, problem.Unavailable("authorization service unavailable")
	}
	p := principal.FromContext(ctx)
	if slices.Contains(a.elevated, perm) && !p.AdminMode {
		return authzclient.Scope{}, nil
	}
	s, _ := a.scope(p.ID, perm)
	return s, nil
}

// Covers reports whether s includes target by site, ID, or project (itself or a parent).
func Covers(s authzclient.Scope, target arn.ARN, parents []arn.ARN) bool {
	if s.All || slices.Contains(s.Sites, target.Site) {
		return true
	}
	if id := target.Leaf().ID; id != arn.Wildcard && slices.Contains(s.IDs, id) {
		return true
	}
	inProject := func(a arn.ARN) bool { return a.Service == "projects" && slices.Contains(s.Projects, a.Leaf().ID) }
	return inProject(target) || slices.ContainsFunc(parents, inProject)
}
