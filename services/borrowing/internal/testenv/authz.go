package testenv

import (
	"context"
	"slices"
	"sync"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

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
	p := principal.FromContext(ctx)
	if s, ok := a.grants[p.ID][perm]; ok {
		return s, true
	}
	s, ok := a.grants["*"][perm]
	return s, ok
}

func elevated(perm string) bool { return perm == "borrowing.sheet.read_all" }

// Check implements api.Authorizer.
func (a *Authz) Check(ctx context.Context, perm string, target arn.ARN, parents ...arn.ARN) error {
	p := principal.FromContext(ctx)
	switch {
	case a.Fail:
		return problem.Unavailable("authorization service unavailable")
	case !p.Authenticated():
		return problem.Unauthorized("authentication required")
	}
	s, ok := a.scope(ctx, perm)
	if !ok || !covers(s, target, parents) {
		return problem.Forbidden("permission denied")
	}
	if elevated(perm) && !p.AdminMode {
		return problem.Forbidden("admin mode is required").WithCode("admin_mode_required")
	}
	return nil
}

func covers(s authzclient.Scope, target arn.ARN, parents []arn.ARN) bool {
	if s.All || slices.Contains(s.IDs, target.Leaf().ID) {
		return true
	}
	for _, p := range parents {
		if p.Service == "settings" && slices.Contains(s.Sites, p.Site) {
			return true
		}
		if p.Service == "projects" && slices.Contains(s.Projects, p.Leaf().ID) {
			return true
		}
	}
	return false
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
