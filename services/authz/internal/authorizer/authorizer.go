// Package authorizer takes authorization decisions: checks through Permify, scopes and
// effective permissions from the MongoDB grants.
package authorizer

import (
	"context"
	"sync"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/catalog"
	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
)

// Directory reads roles, assignments and keys.
type Directory interface {
	// SubjectRoles returns the non-deleted roles actively assigned to a subject.
	SubjectRoles(ctx context.Context, kind model.SubjectKind, id string) ([]model.Role, error)
	RoleByName(ctx context.Context, name, projectID string) (model.Role, bool, error)
	Key(ctx context.Context, id string) (model.APIKey, bool, error)
	// RolesGranting returns the non-deleted roles with at least one grant of permission.
	RolesGranting(ctx context.Context, permission string) ([]model.Role, error)
	// RoleUserIDs returns the users actively assigned to any of the roles.
	RoleUserIDs(ctx context.Context, roleIDs []string) ([]string, error)
	// ProjectSite returns the real site of a project, "" when unknown.
	ProjectSite(ctx context.Context, projectID string) (string, error)
}

// Engine evaluates relationship checks.
type Engine interface {
	Check(ctx context.Context, q schema.Query, subject schema.Subject, extra ...schema.Tuple) (bool, error)
}

// Options tune decisions.
type Options struct {
	// DefaultRole is the name of a global role implicitly held by every user principal.
	DefaultRole  string
	StepUpACR    string
	StepUpMaxAge time.Duration
}

// Authorizer takes decisions.
type Authorizer struct {
	dir  Directory
	eng  Engine
	opts Options
	now  func() time.Time

	mu          sync.Mutex
	defRole     *model.Role
	defRoleTime time.Time
}

// New returns an authorizer.
func New(dir Directory, eng Engine, opts Options) *Authorizer {
	if opts.StepUpACR == "" {
		opts.StepUpACR = "passkey"
	}
	if opts.StepUpMaxAge == 0 {
		opts.StepUpMaxAge = 15 * time.Minute
	}
	return &Authorizer{dir: dir, eng: eng, opts: opts, now: time.Now}
}

// defaultRole returns the default user role (cached for 30 seconds), or nil.
func (a *Authorizer) defaultRole(ctx context.Context) (*model.Role, error) {
	if a.opts.DefaultRole == "" {
		return nil, nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.now().Sub(a.defRoleTime) < 30*time.Second {
		return a.defRole, nil
	}
	r, found, err := a.dir.RoleByName(ctx, a.opts.DefaultRole, "")
	if err != nil {
		return nil, err
	}
	a.defRole, a.defRoleTime = nil, a.now()
	if found {
		a.defRole = &r
	}
	return a.defRole, nil
}

// roles returns the roles of a subject, default user role included.
func (a *Authorizer) roles(ctx context.Context, kind model.SubjectKind, id string) ([]model.Role, error) {
	roles, err := a.dir.SubjectRoles(ctx, kind, id)
	if err != nil || kind != model.SubjectUser {
		return roles, err
	}
	def, err := a.defaultRole(ctx)
	if def != nil {
		roles = append(roles, *def)
	}
	return roles, err
}

// holder is one subject whose permissions must all allow the action.
type holder struct {
	kind  model.SubjectKind
	id    string
	extra []schema.Tuple
}

// holders returns the subjects to check for p: the user, or the key and its user owner.
// It returns nil when the principal holds nothing (anonymous, unknown or unusable key).
func (a *Authorizer) holders(ctx context.Context, p principal.Principal) ([]holder, error) {
	user := func(id string) (holder, error) {
		h := holder{kind: model.SubjectUser, id: id}
		r, err := a.defaultRole(ctx)
		if r != nil {
			h.extra = []schema.Tuple{schema.MembershipTuple(*r, model.SubjectUser, id)}
		}
		return h, err
	}
	switch {
	case p.Kind == principal.KindUser && p.ID != "":
		h, err := user(p.ID)
		return []holder{h}, err
	case p.Kind == principal.KindAPIKey && p.ID != "":
		k, found, err := a.dir.Key(ctx, p.ID)
		if err != nil || !found || !k.Usable(a.now()) {
			return nil, err
		}
		out := []holder{{kind: model.SubjectAPIKey, id: k.ID}}
		if k.OwnerKind == principal.OwnerUser {
			h, err := user(k.OwnerID)
			return append(out, h), err
		}
		return out, nil
	}
	return nil, nil
}

// projectSite returns the real site of a project, "" when it is unknown or no project is named.
func (a *Authorizer) projectSite(ctx context.Context, projectID string) (string, error) {
	if projectID == "" {
		return "", nil
	}
	return a.dir.ProjectSite(ctx, projectID)
}

// Decide evaluates a permission on target for p.
func (a *Authorizer) Decide(ctx context.Context, p principal.Principal, permission, target string, parents []string) (authzv1.Reason, error) {
	perm, ok := catalog.Get(permission)
	if !ok {
		return authzv1.Reason_REASON_UNKNOWN_PERMISSION, nil
	}
	if p.Kind == principal.KindService {
		if serviceAccess(p, permission) == full {
			return authzv1.Reason_REASON_ALLOWED, nil
		}
		return authzv1.Reason_REASON_DENIED, nil
	}
	site, err := a.projectSite(ctx, schema.ProjectOf(target, parents))
	if err != nil {
		return authzv1.Reason_REASON_DENIED, err
	}
	q, err := schema.ResolveCheck(perm, target, parents, site)
	if err != nil {
		return authzv1.Reason_REASON_DENIED, nil
	}
	hs, err := a.holders(ctx, p)
	if err != nil || len(hs) == 0 {
		return authzv1.Reason_REASON_DENIED, err
	}
	for _, h := range hs {
		ok, err := a.eng.Check(ctx, q, schema.SubjectOf(h.kind, h.id), h.extra...)
		if err != nil || !ok {
			return authzv1.Reason_REASON_DENIED, err
		}
	}
	return a.gate(perm, p), nil
}

// gate applies the admin mode and step-up requirements to an allowed permission.
func (a *Authorizer) gate(perm catalog.Permission, p principal.Principal) authzv1.Reason {
	switch {
	case perm.Elevated && !p.AdminMode:
		return authzv1.Reason_REASON_ADMIN_MODE_REQUIRED
	case perm.Sensitive && !p.SteppedUp(a.opts.StepUpACR, a.opts.StepUpMaxAge, a.now()):
		return authzv1.Reason_REASON_STEP_UP_REQUIRED
	}
	return authzv1.Reason_REASON_ALLOWED
}

// Check is the in-process equivalent of authzclient.Client.Check for the principal in ctx.
func (a *Authorizer) Check(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) error {
	p := principal.FromContext(ctx)
	if !p.Authenticated() {
		return problem.Unauthorized("authentication required")
	}
	raw := make([]string, len(parents))
	for i, pa := range parents {
		raw[i] = pa.String()
	}
	reason, err := a.Decide(ctx, p, permission, target.String(), raw)
	if err != nil {
		return problem.Unavailable("authorization unavailable").Wrap(err)
	}
	return Problem(reason)
}

// Problem converts a reason to nil (allowed) or a forbidden problem.
func Problem(r authzv1.Reason) error {
	switch r {
	case authzv1.Reason_REASON_ALLOWED:
		return nil
	case authzv1.Reason_REASON_STEP_UP_REQUIRED:
		return problem.Forbidden("a recent passkey validation is required").WithCode("step_up_required")
	case authzv1.Reason_REASON_ADMIN_MODE_REQUIRED:
		return problem.Forbidden("admin mode is required").WithCode("admin_mode_required")
	}
	return problem.Forbidden("permission denied")
}
