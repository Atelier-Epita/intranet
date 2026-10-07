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

type parents struct {
	site, project, projectSite string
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

func parseParents(target arn.ARN, raw []string) (parents, error) {
	ps := parents{site: siteOf(target)}
	if pid := projectPath(target); pid != "" {
		ps.project, ps.projectSite = pid, siteOf(target)
	}
	for _, s := range raw {
		a, err := arn.Parse(s)
		if err != nil || a.IsPattern() && a.Site != arn.Wildcard {
			return ps, fmt.Errorf("%w: parent %q", ErrTarget, s)
		}
		switch {
		case a.Service == "settings" && a.Leaf().Type == "site" && ps.site == "":
			ps.site = a.Leaf().ID
		case a.Service == "projects" && len(a.Path) == 1 && a.Path[0].Type == "project" && ps.project == "":
			ps.project, ps.projectSite = a.Path[0].ID, siteOf(a)
		}
	}
	return ps, nil
}

// ResolveCheck resolves a check of p on target (a resource, a collection pattern, a site or the
// organization) with the given parent ARNs.
func ResolveCheck(p catalog.Permission, target string, rawParents []string) (Query, error) {
	a, err := arn.Parse(target)
	if err != nil {
		return Query{}, fmt.Errorf("%w: %w", ErrTarget, err)
	}
	ps, err := parseParents(a, rawParents)
	if err != nil {
		return Query{}, err
	}
	q := Query{Permission: p.Relation()}
	leaf := a.Leaf()
	switch {
	case a.Descendants && len(a.Path) == 1 && ps.project != "",
		len(a.Path) == 1 && a.Service == "projects" && leaf.Type == "project" && leaf.ID != arn.Wildcard:
		if !onProject(p) {
			return Query{}, fmt.Errorf("%w: %s is not defined on projects", ErrTarget, p.Name)
		}
		q.Entity = Node{Project, leaf.ID}
		q.linkProject(leaf.ID, siteOf(a))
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
			q.linkProject(ps.project, ps.projectSite)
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
