package testenv

import (
	"context"
	"errors"
	"slices"
	"sync"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/clients"
)

// Org fakes the authz organisation settings.
type Org struct {
	mu  sync.Mutex
	Org clients.Organization
	Err error
}

// Organization implements invoice.Organization.
func (o *Org) Organization(context.Context) (clients.Organization, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.Org, o.Err
}

// Upload is a stored file.
type Upload struct {
	ID, Owner, Name, Purpose string
	Parents                  []string
	Data                     []byte
}

// Files fakes the files service.
type Files struct {
	mu      sync.Mutex
	Uploads []Upload
	Fail    bool
}

// Upload implements invoice.Files.
func (f *Files) Upload(_ context.Context, owner string, parents []string, name, purpose string, data []byte) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Fail {
		return "", problem.Unavailable("files unavailable")
	}
	u := Upload{ID: ids.New(), Owner: owner, Parents: parents, Name: name, Purpose: purpose, Data: data}
	f.Uploads = append(f.Uploads, u)
	return u.ID, nil
}

// Count returns the number of uploads.
func (f *Files) Count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.Uploads)
}

// Authz is a fake authorizer granting scopes per user and permission.
type Authz struct {
	mu     sync.Mutex
	grants map[string]map[string]authzclient.Scope
	// Fail makes every call fail with a dependency error.
	Fail bool
	// Batches counts CheckMany calls.
	Batches int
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
	if s, ok := a.grants[principal.FromContext(ctx).ID][perm]; ok {
		return s, true
	}
	s, ok := a.grants["*"][perm]
	return s, ok
}

// Check implements api.Authorizer: a grant covers a target when its scope is global, holds the
// target site, the target ID, or the project of a project parent.
func (a *Authz) Check(ctx context.Context, perm string, target arn.ARN, parents ...arn.ARN) error {
	p := principal.FromContext(ctx)
	switch {
	case a.Fail:
		return problem.Unavailable("authorization service unavailable")
	case !p.Authenticated():
		return problem.Unauthorized("authentication required")
	}
	s, ok := a.scope(ctx, perm)
	if ok && covers(s, target, parents) {
		return nil
	}
	return problem.Forbidden("permission denied")
}

// CheckMany implements api.Authorizer.
func (a *Authz) CheckMany(ctx context.Context, items []authzclient.Item) ([]error, error) {
	if a.Fail {
		return nil, problem.Unavailable("authorization service unavailable")
	}
	a.mu.Lock()
	a.Batches++
	a.mu.Unlock()
	out := make([]error, len(items))
	for i, it := range items {
		out[i] = a.Check(ctx, it.Permission, it.Target, it.Parents...)
	}
	return out, nil
}

// Lookup implements api.Authorizer.
func (a *Authz) Lookup(ctx context.Context, perm string) (authzclient.Scope, error) {
	if a.Fail {
		return authzclient.Scope{}, problem.Unavailable("authorization service unavailable")
	}
	s, _ := a.scope(ctx, perm)
	return s, nil
}

func covers(s authzclient.Scope, target arn.ARN, parents []arn.ARN) bool {
	if s.All || slices.Contains(s.Sites, target.Site) {
		return true
	}
	if id := target.Leaf().ID; id != arn.Wildcard && slices.Contains(s.IDs, id) {
		return true
	}
	for _, p := range parents {
		if p.Service == "projects" && slices.Contains(s.Projects, p.Leaf().ID) {
			return true
		}
	}
	return false
}

// ErrKeys is returned by a failing keyring.
var ErrKeys = errors.New("keyring down")
