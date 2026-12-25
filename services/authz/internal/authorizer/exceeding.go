package authorizer

import (
	"context"
	"slices"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/catalog"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
)

// Exceeding returns the permissions of grants that p does not hold at least as widely, sorted: nobody gives,
// or takes from somebody else, more than they have. A wildcard also gives the permissions added later: only
// a wildcard covers it. Admin mode and step-up are ignored, as they gate the use of a permission. Services are
// bounded by servicePermissions instead. Grants that have no effect are ignored.
func (a *Authorizer) Exceeding(ctx context.Context, p principal.Principal, grants []model.Grant) ([]string, error) {
	if p.Kind == principal.KindService {
		return nil, nil
	}
	hs, err := a.holders(ctx, p)
	if err != nil {
		return nil, err
	}
	stored := make([][]model.Grant, len(hs))
	for i, h := range hs {
		if stored[i], err = a.storedGrants(ctx, h); err != nil {
			return nil, err
		}
	}
	single := bound{a: a, held: covering(stored, ""), scopes: map[string]Scope{}}
	var out []string
	for _, g := range grants {
		b := single
		if catalog.IsWildcard(g.Permission) {
			b = bound{a: a, held: covering(stored, g.Permission), scopes: map[string]Scope{}}
		}
		for _, e := range schema.ExpandAll([]model.Grant{g}) {
			ok, err := b.covers(ctx, e)
			if err != nil {
				return nil, err
			}
			if !ok {
				out = append(out, g.Permission)
				break
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

// covering returns the expanded grants of each holder, only those of the wildcards covering the given one
// when it is set.
func covering(stored [][]model.Grant, wildcard string) [][]model.Grant {
	out := make([][]model.Grant, len(stored))
	for i, grants := range stored {
		var keep []model.Grant
		for _, g := range grants {
			if wildcard == "" || catalog.IsWildcard(g.Permission) && strings.HasPrefix(wildcard, strings.TrimSuffix(g.Permission, catalog.Wildcard)) {
				keep = append(keep, g)
			}
		}
		out[i] = schema.ExpandAll(keep)
	}
	return out
}

// bound compares grants of one permission with what each holder has.
type bound struct {
	a      *Authorizer
	held   [][]model.Grant
	scopes map[string]Scope // by permission
}

// covers reports whether the holders have g at least as widely. A grant without effect is covered.
func (b bound) covers(ctx context.Context, g model.Grant) (bool, error) {
	perm, ok := catalog.Get(g.Permission)
	if !ok {
		return true, nil
	}
	t, err := schema.Resolve(perm, g.Resource)
	if err != nil {
		return true, nil
	}
	// The writer of the grant chose the site and the project of its pattern: only the real ones count.
	switch t.Level {
	case schema.LevelProject:
		if t.Site, err = b.a.projectSite(ctx, t.Project); err != nil {
			return false, err
		}
	case schema.LevelResource:
		t.Site, t.Project = "", ""
	}
	s, ok := b.scopes[perm.Name]
	if !ok {
		if s, err = b.a.scopeOf(ctx, perm, b.held); err != nil {
			return false, err
		}
		b.scopes[perm.Name] = s
	}
	return s.covers(t), nil
}
