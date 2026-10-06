package schema

import (
	"errors"
	"fmt"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/catalog"
)

// ErrPattern is returned for grant patterns that do not map to a hierarchy node.
var ErrPattern = errors.New("schema: invalid grant pattern")

// Level is the hierarchy level of a grant.
type Level int

// Grant levels.
const (
	LevelOrganization Level = iota + 1
	LevelSite
	LevelProject
	LevelResource
)

// Target is the hierarchy node a grant applies to.
type Target struct {
	Level Level
	// Site is the site of the node, empty when unknown.
	Site string
	// Project is the project of the node (project level, or resource under a project path).
	Project string
	// ID is the resource ID (resource level).
	ID string
}

// Node is a Permify entity reference.
type Node struct {
	Type string
	ID   string
}

// Node returns the Permify entity holding the grant and the grant relation.
func (t Target) Node(p catalog.Permission) (Node, string) {
	switch t.Level {
	case LevelOrganization:
		return Node{Organization, OrganizationID}, GrantRelation(p)
	case LevelSite:
		return Node{Site, t.Site}, GrantRelation(p)
	case LevelProject:
		return Node{Project, t.Project}, GrantRelation(p)
	}
	return Node{p.ResourceType(), t.ID}, p.Action() + "_grant"
}

func resourceOf(p catalog.Permission, a arn.ARN) bool {
	return a.Service+"_"+a.Leaf().Type == p.ResourceType()
}

func siteOf(a arn.ARN) string {
	if a.Site == arn.Wildcard {
		return ""
	}
	return a.Site
}

// projectPath returns the project ID when a is a path under a projects project.
func projectPath(a arn.ARN) string {
	if a.Service == "projects" && len(a.Path) > 0 && a.Path[0].Type == "project" && a.Path[0].ID != arn.Wildcard {
		return a.Path[0].ID
	}
	return ""
}

// Resolve validates a grant of p on pattern and returns its node.
//
// Accepted levels: organization (atl:<svc>:*:<type>/*), site (atl:<svc>:<site>:<type>/*),
// project (atl:projects:<site>:project/<id>/*, project permissions only) and single resource.
func Resolve(p catalog.Permission, pattern string) (Target, error) {
	a, err := arn.Parse(pattern)
	if err != nil {
		return Target{}, fmt.Errorf("%w: %w", ErrPattern, err)
	}
	if pid := projectPath(a); pid != "" && (a.Descendants || (len(a.Path) == 2 && a.Leaf().ID == arn.Wildcard)) {
		if (a.Descendants && len(a.Path) != 1) || (!a.Descendants && !resourceOf(p, a)) {
			return Target{}, fmt.Errorf("%w: %q does not match %s", ErrPattern, pattern, p.Name)
		}
		if p.Scope != catalog.Project {
			return Target{}, fmt.Errorf("%w: %s cannot be granted on a project", ErrPattern, p.Name)
		}
		return Target{Level: LevelProject, Site: siteOf(a), Project: pid}, nil
	}
	if a.Descendants || !resourceOf(p, a) {
		return Target{}, fmt.Errorf("%w: %q does not match %s", ErrPattern, pattern, p.Name)
	}
	leaf := a.Leaf()
	switch {
	case leaf.ID == arn.Wildcard && len(a.Path) == 1 && a.Site == arn.Wildcard:
		return Target{Level: LevelOrganization}, nil
	case leaf.ID == arn.Wildcard && len(a.Path) == 1:
		return Target{Level: LevelSite, Site: a.Site}, nil
	case leaf.ID == arn.Wildcard:
		return Target{}, fmt.Errorf("%w: %q is not a hierarchy node", ErrPattern, pattern)
	}
	switch EntityOf(p.ResourceType()) {
	case Organization:
		if leaf.ID != OrganizationID {
			return Target{}, fmt.Errorf("%w: unknown organization %q", ErrPattern, leaf.ID)
		}
		return Target{Level: LevelOrganization}, nil
	case Site:
		if a.Site != arn.Wildcard && a.Site != leaf.ID {
			return Target{}, fmt.Errorf("%w: site mismatch in %q", ErrPattern, pattern)
		}
		return Target{Level: LevelSite, Site: leaf.ID}, nil
	case Project:
		return Target{Level: LevelProject, Site: siteOf(a), Project: leaf.ID}, nil
	}
	return Target{Level: LevelResource, Site: siteOf(a), Project: projectPath(a), ID: leaf.ID}, nil
}
