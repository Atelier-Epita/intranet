// Package catalog declares every permission of the platform.
//
// Permission names follow "<service>.<resource>.<action>". The authz service
// generates the Permify schema from this catalogue; roles are dynamic and
// grant catalogue permissions on resource nodes.
package catalog

import (
	"fmt"
	"slices"
	"strings"
)

// Scope tells whether a permission may be granted by project roles.
type Scope string

// Scopes.
const (
	// Global permissions can only be granted by global roles (organization or site level).
	Global Scope = "global"
	// Project permissions can also be granted by project roles on their own project.
	Project Scope = "project"
)

// Permission is one grantable capability.
type Permission struct {
	Name  string
	Scope Scope
	// Elevated permissions only apply when the request is in admin mode.
	Elevated bool
	// Sensitive permissions require a recent passkey step-up.
	Sensitive bool
}

// Service returns the service part of the name.
func (p Permission) Service() string { return strings.SplitN(p.Name, ".", 3)[0] }

// ResourceType returns "<service>_<resource>", the Permify entity name.
func (p Permission) ResourceType() string {
	parts := strings.SplitN(p.Name, ".", 3)
	return parts[0] + "_" + parts[1]
}

// Action returns the action part of the name.
func (p Permission) Action() string { return strings.SplitN(p.Name, ".", 3)[2] }

// Relation returns the Permify-safe identifier of the permission ("svc_res_action").
func (p Permission) Relation() string { return strings.ReplaceAll(p.Name, ".", "_") }

var byName = map[string]Permission{}

func init() {
	for _, p := range permissions {
		if len(strings.Split(p.Name, ".")) != 3 {
			panic(fmt.Sprintf("catalog: invalid permission name %q", p.Name))
		}
		if _, dup := byName[p.Name]; dup {
			panic(fmt.Sprintf("catalog: duplicate permission %q", p.Name))
		}
		byName[p.Name] = p
	}
}

// All returns every permission sorted by name.
func All() []Permission {
	out := slices.Clone(permissions)
	slices.SortFunc(out, func(a, b Permission) int { return strings.Compare(a.Name, b.Name) })
	return out
}

// Get returns a permission by name.
func Get(name string) (Permission, bool) {
	p, ok := byName[name]
	return p, ok
}

// ResourceTypes returns the distinct resource types, sorted.
func ResourceTypes() []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range permissions {
		if rt := p.ResourceType(); !seen[rt] {
			seen[rt] = true
			out = append(out, rt)
		}
	}
	slices.Sort(out)
	return out
}

// ProjectResourceTypes returns resource types having at least one project permission.
func ProjectResourceTypes() []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range permissions {
		if rt := p.ResourceType(); p.Scope == Project && !seen[rt] {
			seen[rt] = true
			out = append(out, rt)
		}
	}
	slices.Sort(out)
	return out
}
