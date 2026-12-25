package authorizer

import (
	"context"
	"slices"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// Roles returns the IDs of the global and project roles p belongs to, sorted.
//
// Users get their active assignments (manual and Keycloak-synced) plus the default user role;
// a delegated principal those of its user; API keys only report the roles assigned to the key itself. Other principals have none.
func (a *Authorizer) Roles(ctx context.Context, p principal.Principal) (global, project []string, err error) {
	var kind model.SubjectKind
	switch {
	case p.ID == "":
		return nil, nil, nil
	case p.Kind == principal.KindUser, p.Kind == principal.KindDelegated:
		kind = model.SubjectUser
	case p.Kind == principal.KindAPIKey:
		k, found, err := a.dir.Key(ctx, p.ID)
		if err != nil || !found || !k.Usable(a.now()) {
			return nil, nil, err
		}
		kind = model.SubjectAPIKey
	default:
		return nil, nil, nil
	}
	roles, err := a.roles(ctx, kind, p.ID)
	if err != nil {
		return nil, nil, err
	}
	for _, r := range roles {
		switch {
		case r.Scope == model.ScopeProject && !slices.Contains(project, r.ID):
			project = append(project, r.ID)
		case r.Scope != model.ScopeProject && !slices.Contains(global, r.ID):
			global = append(global, r.ID)
		}
	}
	slices.Sort(global)
	slices.Sort(project)
	return global, project, nil
}
