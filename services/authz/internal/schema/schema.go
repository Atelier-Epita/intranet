// Package schema generates the Permify schema from the permission catalogue and maps
// grants, assignments and checks to Permify entities and tuples.
//
// Entities: user, api_key, role, project_role, organization, site, project and one entity per
// catalogue resource type ("<service>_<resource>"). The settings organization/site and the
// projects project resource types are the structural organization, site and project entities.
// Permissions inherit organization → site → project (project-scoped permissions) → resource.
package schema

import (
	"slices"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/catalog"
)

// Structural entity types.
const (
	User         = "user"
	APIKey       = "api_key"
	Role         = "role"
	ProjectRole  = "project_role"
	Organization = "organization"
	Site         = "site"
	Project      = "project"
	// OrganizationID is the single organization entity ID.
	OrganizationID = "main"
	// Member is the role membership relation.
	Member = "member"
)

// structural maps catalogue resource types to structural entities.
var structural = map[string]string{
	"settings_organization": Organization,
	"settings_site":         Site,
	"projects_project":      Project,
}

// EntityOf returns the Permify entity type of a catalogue resource type.
func EntityOf(resourceType string) string {
	if e, ok := structural[resourceType]; ok {
		return e
	}
	return resourceType
}

// GrantRelation is the relation holding grants of p on a structural node.
func GrantRelation(p catalog.Permission) string { return p.Relation() + "_grant" }

// onProject reports whether p is defined on the project entity.
func onProject(p catalog.Permission) bool {
	return p.Scope == catalog.Project || p.ResourceType() == "projects_project"
}

// grantSubjects returns the allowed subjects of a grant relation.
func grantSubjects(project bool) string {
	if project {
		return "@role#member @project_role#member @api_key"
	}
	return "@role#member @api_key"
}

// hasProjectRelation reports whether a resource entity has a "project" parent relation.
func hasProjectRelation(rt string) bool { return slices.Contains(catalog.ProjectResourceTypes(), rt) }

// Generate returns the Permify schema for the whole catalogue.
func Generate() string {
	perms := catalog.All()
	var b strings.Builder
	w := func(lines ...string) {
		for _, l := range lines {
			b.WriteString(l + "\n")
		}
	}
	w("entity user {}", "", "entity api_key {}", "")
	w("entity role {", "    relation member @user @api_key", "}", "")
	w("entity project_role {", "    relation member @user @api_key", "}", "")

	w("entity organization {")
	for _, p := range perms {
		w("    relation "+GrantRelation(p)+" "+grantSubjects(false),
			"    permission "+p.Relation()+" = "+GrantRelation(p))
	}
	w("}", "", "entity site {", "    relation organization @organization")
	for _, p := range perms {
		w("    relation "+GrantRelation(p)+" "+grantSubjects(false),
			"    permission "+p.Relation()+" = "+GrantRelation(p)+" or organization."+p.Relation())
	}
	w("}", "", "entity project {", "    relation organization @organization", "    relation site @site")
	for _, p := range perms {
		if onProject(p) {
			w("    relation "+GrantRelation(p)+" "+grantSubjects(p.Scope == catalog.Project),
				"    permission "+p.Relation()+" = "+GrantRelation(p)+" or site."+p.Relation()+" or organization."+p.Relation())
		}
	}
	w("}")

	for _, rt := range catalog.ResourceTypes() {
		if _, ok := structural[rt]; ok {
			continue
		}
		project := hasProjectRelation(rt)
		w("", "entity "+rt+" {", "    relation organization @organization", "    relation site @site")
		if project {
			w("    relation project @project")
		}
		for _, p := range perms {
			if p.ResourceType() != rt {
				continue
			}
			expr := p.Action() + "_grant or site." + p.Relation() + " or organization." + p.Relation()
			if p.Scope == catalog.Project {
				expr += " or project." + p.Relation()
			}
			w("    relation "+p.Action()+"_grant "+grantSubjects(p.Scope == catalog.Project),
				"    permission "+p.Action()+" = "+expr)
		}
		w("}")
	}
	return b.String()
}

// RetiredTypes returns the entity types that left the schema: their stored tuples have to be deleted.
func RetiredTypes() []string { return []string{"sales_item"} }

// EntityTypes returns every entity type of the schema.
func EntityTypes() []string {
	out := []string{User, APIKey, Role, ProjectRole, Organization, Site, Project}
	for _, rt := range catalog.ResourceTypes() {
		if _, ok := structural[rt]; !ok {
			out = append(out, rt)
		}
	}
	return out
}
