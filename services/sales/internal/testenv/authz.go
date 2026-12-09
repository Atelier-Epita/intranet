package testenv

import (
	"context"
	"sync"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Authz is a fake authorizer granting permissions per user ("*" for everyone), on every site or
// on given sites only.
type Authz struct {
	mu sync.Mutex
	// grants maps user → permission → sites ("*" for all).
	grants map[string]map[string]map[string]bool
	// Fail makes every call fail with a dependency error.
	Fail bool
	// Targets records the checked targets.
	Targets []string
}

// NewAuthz returns a fake with no grants.
func NewAuthz() *Authz { return &Authz{grants: map[string]map[string]map[string]bool{}} }

// Grant gives perms to user everywhere.
func (a *Authz) Grant(user string, perms ...string) { a.GrantOn(user, arn.Wildcard, perms...) }

// GrantOn gives perms to user on one site.
func (a *Authz) GrantOn(user, site string, perms ...string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.grants[user] == nil {
		a.grants[user] = map[string]map[string]bool{}
	}
	for _, p := range perms {
		if a.grants[user][p] == nil {
			a.grants[user][p] = map[string]bool{}
		}
		a.grants[user][p][site] = true
	}
}

func (a *Authz) sites(user, perm string) map[string]bool {
	out := map[string]bool{}
	for _, u := range []string{user, "*"} {
		for s := range a.grants[u][perm] {
			out[s] = true
		}
	}
	return out
}

// Check implements api.Authorizer: a site grant covers the resources of that site.
func (a *Authz) Check(ctx context.Context, perm string, target arn.ARN, _ ...arn.ARN) error {
	p := principal.FromContext(ctx)
	a.mu.Lock()
	defer a.mu.Unlock()
	a.Targets = append(a.Targets, target.String())
	sites := a.sites(p.ID, perm)
	switch {
	case a.Fail:
		return problem.Unavailable("authorization service unavailable")
	case !p.Authenticated():
		return problem.Unauthorized("authentication required")
	case sites[arn.Wildcard] || target.Site != arn.Wildcard && sites[target.Site]:
		return nil
	}
	return problem.Forbidden("permission denied")
}

// Lookup implements api.Authorizer.
func (a *Authz) Lookup(ctx context.Context, perm string) (authzclient.Scope, error) {
	p := principal.FromContext(ctx)
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.Fail {
		return authzclient.Scope{}, problem.Unavailable("authorization service unavailable")
	}
	sites := a.sites(p.ID, perm)
	if sites[arn.Wildcard] {
		return authzclient.Scope{All: true}, nil
	}
	sc := authzclient.Scope{}
	for s := range sites {
		sc.Sites = append(sc.Sites, s)
	}
	return sc, nil
}
