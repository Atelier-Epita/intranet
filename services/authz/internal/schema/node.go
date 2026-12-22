package schema

import (
	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/catalog"
)

// ResolveNode returns the hierarchy node evaluated by a check of p on target with the given
// parents: the organization, a site, a project or a single resource (with its site and project).
// projectSite is the one of ResolveCheck.
func ResolveNode(p catalog.Permission, target string, rawParents []string, projectSite string) (Target, error) {
	q, err := ResolveCheck(p, target, rawParents, projectSite)
	if err != nil {
		return Target{}, err
	}
	a, _ := arn.Parse(target)
	ps, _ := verified(a, rawParents, projectSite)
	switch q.Entity.Type {
	case Organization:
		return Target{Level: LevelOrganization}, nil
	case Site:
		return Target{Level: LevelSite, Site: q.Entity.ID}, nil
	case Project:
		return Target{Level: LevelProject, Site: ps.site, Project: q.Entity.ID}, nil
	}
	t := Target{Level: LevelResource, Site: ps.site, ID: q.Entity.ID}
	if hasProjectRelation(p.ResourceType()) {
		t.Project = ps.project
	}
	return t, nil
}

// Covers reports whether a grant on node g applies to node t.
func (g Target) Covers(t Target) bool {
	switch g.Level {
	case LevelOrganization:
		return true
	case LevelSite:
		return t.Level != LevelOrganization && t.Site != "" && t.Site == g.Site
	case LevelProject:
		return (t.Level == LevelProject || t.Level == LevelResource) && t.Project != "" && t.Project == g.Project
	case LevelResource:
		return t.Level == LevelResource && t.ID == g.ID
	}
	return false
}
