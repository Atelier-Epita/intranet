package authorizer

import (
	"context"
	"errors"
	"slices"

	"github.com/Atelier-Epita/intranet/pkg/catalog"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
)

// ErrUnknownPermission is returned by Subjects for permissions missing from the catalogue.
var ErrUnknownPermission = errors.New("authorizer: unknown permission")

// Holders lists the users holding a permission on a resource.
type Holders struct {
	// UserIDs are the explicit holders, sorted.
	UserIDs []string
	// DefaultRole is true when the default user role grants the permission (every user holds it).
	DefaultRole bool
}

// Subjects returns the users holding permission on target (with its parents).
//
// Holders are users actively assigned (manually or through Keycloak sync) to a non-deleted global
// or project role with a grant covering the target node. API keys are never returned. Admin mode
// and step-up requirements are ignored: they gate the use of a permission, not its possession.
func (a *Authorizer) Subjects(ctx context.Context, permission, target string, parents []string) (Holders, error) {
	perm, ok := catalog.Get(permission)
	if !ok {
		return Holders{}, ErrUnknownPermission
	}
	site, err := a.projectSite(ctx, schema.ProjectOf(target, parents))
	if err != nil {
		return Holders{}, err
	}
	node, err := schema.ResolveNode(perm, target, parents, site)
	if err != nil {
		return Holders{}, err
	}
	roles, err := a.dir.RolesGranting(ctx, permission)
	if err != nil {
		return Holders{}, err
	}
	var out Holders
	def, err := a.defaultRole(ctx)
	if err != nil {
		return Holders{}, err
	}
	if def != nil && grants(perm, *def, node) {
		out.DefaultRole = true
	}
	var roleIDs []string
	for _, r := range roles {
		if (def == nil || r.ID != def.ID) && grants(perm, r, node) {
			roleIDs = append(roleIDs, r.ID)
		}
	}
	if len(roleIDs) == 0 {
		return out, nil
	}
	users, err := a.dir.RoleUserIDs(ctx, roleIDs)
	if err != nil {
		return Holders{}, err
	}
	slices.Sort(users)
	out.UserIDs = slices.Compact(users)
	return out, nil
}

// grants reports whether role r holds perm on node.
func grants(perm catalog.Permission, r model.Role, node schema.Target) bool {
	for _, g := range schema.ExpandAll(r.Grants) {
		if g.Permission != perm.Name {
			continue
		}
		t, err := schema.Resolve(perm, g.Resource)
		if err == nil && t.Covers(node) {
			return true
		}
	}
	return false
}
