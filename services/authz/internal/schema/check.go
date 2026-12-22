package schema

import (
	"errors"
	"fmt"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/catalog"
)

// ErrTarget is returned when a check target cannot be evaluated for a permission.
var ErrTarget = errors.New("schema: invalid check target")

// Query is a resolved permission check, without its subject.
type Query struct {
	Entity     Node
	Permission string
	// Context holds the contextual tuples linking the entity to its ancestors.
	Context []Tuple
}

// parents are the verified ancestors of a check target, empty when unknown.
type parents struct {
	site, project string
}

func (q *Query) link(e Node, rel string, parent Node) {
	q.Context = append(q.Context, Tuple{Entity: e, Relation: rel, Subject: Subject{Type: parent.Type, ID: parent.ID}})
}

// linkSite links a site to the organization.
func (q *Query) linkSite(site string) {
	q.link(Node{Site, site}, Organization, Node{Organization, OrganizationID})
}

// linkProject links a project to its site and the organization.
func (q *Query) linkProject(id, site string) {
	q.link(Node{Project, id}, Organization, Node{Organization, OrganizationID})
	if site != "" {
		q.link(Node{Project, id}, Site, Node{Site, site})
		q.linkSite(site)
	}
}

// claimed reads the site and project of target, completed by the parents given by the caller.
func claimed(target arn.ARN, raw []string) (parents, error) {
	ps := parents{site: siteOf(target), project: projectPath(target)}
	for _, s := range raw {
		a, err := arn.Parse(s)
		if err != nil || a.IsPattern() && a.Site != arn.Wildcard {
			return ps, fmt.Errorf("%w: parent %q", ErrTarget, s)
		}
		switch {
		case a.Service == "settings" && a.Leaf().Type == "site" && ps.site == "":
			ps.site = a.Leaf().ID
		case a.Service == "projects" && len(a.Path) == 1 && a.Path[0].Type == "project" && ps.project == "":
			ps.project = a.Path[0].ID
		}
	}
	return ps, nil
}

// ProjectOf returns the project a check of target with the given parents names, "" for none.
func ProjectOf(target string, rawParents []string) string {
	a, err := arn.Parse(target)
	if err != nil {
		return ""
	}
	ps, _ := claimed(a, rawParents)
	return ps.project
}

// verified drops the claimed ancestors that contradict projectSite, the real site of the project
// ("" when unknown). A project and its own resources are only on its real site; any other resource
// only belongs to a project of its own site.
func verified(target arn.ARN, raw []string, projectSite string) (parents, error) {
	ps, err := claimed(target, raw)
	if err != nil || ps.project == "" || ps.site != "" && ps.site == projectSite {
		return ps, err
	}
	if projectPath(target) != "" {
		ps.site = ""
	} else {
		ps.project = ""
	}
	return ps, nil
}

// ResolveCheck resolves a check of p on target (a resource, a collection pattern, a site or the
// organization) with the given parent ARNs. Callers may forge the parents: projectSite is the real site
// of the project they name (see ProjectOf), "" when unknown.
func ResolveCheck(p catalog.Permission, target string, rawParents []string, projectSite string) (Query, error) {
	a, err := arn.Parse(target)
	if err != nil {
		return Query{}, fmt.Errorf("%w: %w", ErrTarget, err)
	}
	ps, err := verified(a, rawParents, projectSite)
	if err != nil {
		return Query{}, err
	}
	q := Query{Permission: p.Relation()}
	leaf := a.Leaf()
	switch {
	case len(a.Path) == 1 && projectPath(a) != "":
		if !onProject(p) {
			return Query{}, fmt.Errorf("%w: %s is not defined on projects", ErrTarget, p.Name)
		}
		q.Entity = Node{Project, leaf.ID}
		q.linkProject(leaf.ID, ps.site)
	case a.Descendants:
		return Query{}, fmt.Errorf("%w: %q", ErrTarget, target)
	case leaf.ID == arn.Wildcard && len(a.Path) == 1 && a.Site == arn.Wildcard,
		a.Service == "settings" && leaf.Type == "organization" && leaf.ID == OrganizationID:
		q.Entity = Node{Organization, OrganizationID}
	case leaf.ID == arn.Wildcard && len(a.Path) == 1,
		a.Service == "settings" && leaf.Type == "site":
		site := a.Site
		if leaf.ID != arn.Wildcard {
			site = leaf.ID
		}
		q.Entity = Node{Site, site}
		q.linkSite(site)
	case leaf.ID == arn.Wildcard || !resourceOf(p, a):
		return Query{}, fmt.Errorf("%w: %q does not match %s", ErrTarget, target, p.Name)
	default:
		q.Entity, q.Permission = Node{p.ResourceType(), leaf.ID}, p.Action()
		q.link(q.Entity, Organization, Node{Organization, OrganizationID})
		if ps.site != "" {
			q.link(q.Entity, Site, Node{Site, ps.site})
			q.linkSite(ps.site)
		}
		if ps.project != "" && hasProjectRelation(p.ResourceType()) {
			q.link(q.Entity, Project, Node{Project, ps.project})
			q.linkProject(ps.project, ps.site)
		}
	}
	q.Context = dedupe(q.Context)
	return q, nil
}

func dedupe(ts []Tuple) []Tuple {
	seen := map[string]bool{}
	out := ts[:0]
	for _, t := range ts {
		if k := t.Key(); !seen[k] {
			seen[k] = true
			out = append(out, t)
		}
	}
	return out
}
