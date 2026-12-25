package authorizer

import (
	"context"
	"maps"
	"slices"

	"github.com/Atelier-Epita/intranet/pkg/catalog"
	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
)

// Scope is the set of nodes on which a permission is granted.
type Scope struct {
	All bool
	// Sites maps granted site IDs.
	Sites map[string]bool
	// Projects maps granted project IDs to their site (empty when unknown).
	Projects map[string]string
	// IDs maps granted resource IDs to their target.
	IDs map[string]schema.Target
}

func newScope() Scope {
	return Scope{Sites: map[string]bool{}, Projects: map[string]string{}, IDs: map[string]schema.Target{}}
}

func (s *Scope) add(t schema.Target) {
	switch t.Level {
	case schema.LevelOrganization:
		s.All = true
	case schema.LevelSite:
		s.Sites[t.Site] = true
	case schema.LevelProject:
		s.Projects[t.Project] = t.Site
	case schema.LevelResource:
		s.IDs[t.ID] = t
	}
}

// covers reports whether s grants every resource of the target node t.
func (s Scope) covers(t schema.Target) bool {
	switch {
	case s.All:
		return true
	case t.Site != "" && s.Sites[t.Site]:
		return true
	case t.Level == schema.LevelProject || t.Level == schema.LevelResource && t.Project != "":
		if _, ok := s.Projects[t.Project]; ok {
			return true
		}
	}
	_, ok := s.IDs[t.ID]
	return t.Level == schema.LevelResource && ok
}

// Intersect returns the nodes granted by both scopes.
func Intersect(a, b Scope) Scope {
	if a.All {
		return b
	}
	if b.All {
		return a
	}
	out := newScope()
	for site := range a.Sites {
		if b.Sites[site] {
			out.Sites[site] = true
		}
	}
	for _, pair := range [][2]Scope{{a, b}, {b, a}} {
		x, y := pair[0], pair[1]
		for id, site := range x.Projects {
			if y.covers(schema.Target{Level: schema.LevelProject, Project: id, Site: site}) {
				out.Projects[id] = site
			}
		}
		for id, t := range x.IDs {
			if y.covers(t) {
				out.IDs[id] = t
			}
		}
	}
	return out
}

// Sorted returns the granted sites, projects and resource IDs, sorted.
func (s Scope) Sorted() (sites, projects, ids []string) {
	return slices.Sorted(maps.Keys(s.Sites)), slices.Sorted(maps.Keys(s.Projects)), slices.Sorted(maps.Keys(s.IDs))
}

// grantsOf returns every grant held by a subject, wildcards expanded.
func (a *Authorizer) grantsOf(ctx context.Context, h holder) ([]model.Grant, error) {
	out, err := a.storedGrants(ctx, h)
	return schema.ExpandAll(out), err
}

// storedGrants returns every grant held by a subject (role grants, default role, key grants) as written.
func (a *Authorizer) storedGrants(ctx context.Context, h holder) ([]model.Grant, error) {
	roles, err := a.roles(ctx, h.kind, h.id)
	if err != nil {
		return nil, err
	}
	var out []model.Grant
	for _, r := range roles {
		out = append(out, r.Grants...)
	}
	if h.kind == model.SubjectAPIKey {
		k, _, err := a.dir.Key(ctx, h.id)
		if err != nil {
			return nil, err
		}
		out = append(out, k.Grants...)
	}
	return out, nil
}

// heldGrants returns the grants of each holder.
func (a *Authorizer) heldGrants(ctx context.Context, hs []holder) ([][]model.Grant, error) {
	out := make([][]model.Grant, len(hs))
	for i, h := range hs {
		var err error
		if out[i], err = a.grantsOf(ctx, h); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// scopeOf returns the scope on which every holder of held has perm, empty without holder.
func (a *Authorizer) scopeOf(ctx context.Context, perm catalog.Permission, held [][]model.Grant) (Scope, error) {
	out := newScope()
	for i, grants := range held {
		s := newScope()
		for _, g := range grants {
			if g.Permission != perm.Name {
				continue
			}
			t, err := schema.Resolve(perm, g.Resource)
			if err != nil {
				continue
			}
			// Whoever wrote the grant chose its site, which decides the intersection of a key and its owner.
			if t.Project != "" && len(held) > 1 {
				if t.Site, err = a.projectSite(ctx, t.Project); err != nil {
					return newScope(), err
				}
			}
			s.add(t)
		}
		if i == 0 {
			out = s
		} else {
			out = Intersect(out, s)
		}
	}
	return out, nil
}

// Lookup returns the scope on which p holds permission. Unknown permissions, and elevated or
// sensitive ones without admin mode or step-up, yield an empty scope.
func (a *Authorizer) Lookup(ctx context.Context, p principal.Principal, permission string) (Scope, error) {
	perm, ok := catalog.Get(permission)
	if !ok {
		return newScope(), nil
	}
	switch p.Kind {
	case principal.KindService:
		s := newScope()
		s.All = serviceAccess(p, permission) >= lookup
		return s, nil
	case principal.KindDelegated:
		if p, ok = asUser(p, permission); !ok {
			return newScope(), nil
		}
	}
	if a.gate(perm, p) != authzv1.Reason_REASON_ALLOWED {
		return newScope(), nil
	}
	hs, err := a.holders(ctx, p)
	if err != nil || len(hs) == 0 {
		return newScope(), err
	}
	held, err := a.heldGrants(ctx, hs)
	if err != nil {
		return newScope(), err
	}
	return a.scopeOf(ctx, perm, held)
}

// Effective returns the permission names held by p anywhere, and whether one is elevated.
func (a *Authorizer) Effective(ctx context.Context, p principal.Principal) ([]string, bool, error) {
	var names map[string]bool
	if p.Kind == principal.KindService {
		return serviceEffective(p), false, nil
	}
	hs, err := a.holders(ctx, p)
	if err != nil {
		return nil, false, err
	}
	for i, h := range hs {
		grants, err := a.grantsOf(ctx, h)
		if err != nil {
			return nil, false, err
		}
		set := map[string]bool{}
		for _, g := range grants {
			if _, ok := catalog.Get(g.Permission); ok && (i == 0 || names[g.Permission]) {
				set[g.Permission] = true
			}
		}
		names = set
	}
	out := slices.Sorted(maps.Keys(names))
	admin := false
	for _, n := range out {
		perm, _ := catalog.Get(n)
		admin = admin || perm.Elevated
	}
	return out, admin, nil
}
