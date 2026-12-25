package schema

import (
	"fmt"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/catalog"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// anyResource ends the pattern of a wildcard over several resource types.
const anyResource = "*/*"

// Expand returns one grant per permission covered by g. The stored grant stays a wildcard, so that it also
// covers the permissions added later.
//
// "*" applies to atl:*:<site|*>:*/*, "<service>.*" to atl:<service>:<site|*>:*/* and "<service>.<resource>.*" to
// the patterns of its permissions. On a project, a wildcard only covers the project permissions.
func Expand(g model.Grant) ([]model.Grant, error) {
	perms := catalog.Match(g.Permission)
	if len(perms) == 0 || !catalog.IsWildcard(g.Permission) {
		return []model.Grant{g}, nil
	}
	resource := func(catalog.Permission) string { return g.Resource }
	project := false
	if a, err := arn.Parse(g.Resource); err == nil {
		project = projectPath(a) != "" && a.Descendants
		if !project && strings.Count(g.Permission, ".") < 2 {
			return nil, fmt.Errorf("%w: %q does not match %s", ErrPattern, g.Resource, g.Permission)
		}
	} else {
		parts := strings.SplitN(g.Resource, ":", 4)
		service, _, several := strings.Cut(g.Permission, ".")
		if len(parts) != 4 || parts[0] != "atl" || parts[1] != service || parts[3] != anyResource ||
			parts[2] != arn.Wildcard && !arn.ValidSlug(parts[2]) || several && strings.Count(g.Permission, ".") != 1 {
			return nil, fmt.Errorf("%w: %q does not match %s", ErrPattern, g.Resource, g.Permission)
		}
		resource = func(p catalog.Permission) string {
			return arn.New(p.Service(), parts[2], strings.TrimPrefix(p.ResourceType(), p.Service()+"_"), arn.Wildcard).String()
		}
	}
	var out []model.Grant
	for _, p := range perms {
		if !project || p.Scope == catalog.Project {
			out = append(out, model.Grant{Permission: p.Name, Resource: resource(p)})
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%w: %s cannot be granted on a project", ErrPattern, g.Permission)
	}
	return out, nil
}

// ExpandAll expands every grant. Invalid ones give nothing.
func ExpandAll(grants []model.Grant) []model.Grant {
	out := make([]model.Grant, 0, len(grants))
	for _, g := range grants {
		if es, err := Expand(g); err == nil {
			out = append(out, es...)
		}
	}
	return out
}
