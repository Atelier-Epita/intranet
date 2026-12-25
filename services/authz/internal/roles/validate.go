package roles

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/catalog"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
)

// MaxGrants bounds the grants of a role or key.
const MaxGrants = 500

var idRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,127}$`)

// ValidID reports whether id is usable as a project, user or key identifier.
func ValidID(id string) bool { return idRe.MatchString(id) }

// ValidateGrants checks every grant, a permission or a wildcard. When projectID is set, grants are restricted
// to project permissions on that project.
func ValidateGrants(grants []model.Grant, projectID string) error {
	if len(grants) > MaxGrants {
		return problem.Validation(map[string]string{"grants": "max"})
	}
	fields := map[string]string{}
	for i, g := range grants {
		if field, code := validateGrant(g, projectID); code != "" {
			fields[fmt.Sprintf("grants.%d%s", i, field)] = code
		}
	}
	return problem.Invalid(fields)
}

// validateGrant returns the invalid field of g and its error code, "" when g is valid.
func validateGrant(g model.Grant, projectID string) (field, code string) {
	if len(catalog.Match(g.Permission)) == 0 {
		return ".permission", "unknown_permission"
	}
	es, err := schema.Expand(g)
	if err != nil {
		return ".resource", "invalid_pattern"
	}
	for _, e := range es {
		p, _ := catalog.Get(e.Permission)
		t, err := schema.Resolve(p, e.Resource)
		if err != nil {
			return ".resource", "invalid_pattern"
		}
		if projectID != "" && (p.Scope != catalog.Project || t.Project != projectID) {
			return "", "project_permission_required"
		}
	}
	return "", ""
}

// Input holds editable role fields.
type Input struct {
	Name         string          `json:"name" binding:"required,min=1,max=100"`
	Description  string          `json:"description" binding:"max=1000"`
	Scope        model.RoleScope `json:"scope" binding:"omitempty,oneof=global project"`
	ProjectID    string          `json:"project_id" binding:"max=128"`
	KeycloakRole string          `json:"keycloak_role" binding:"max=100"`
	Grants       []model.Grant   `json:"grants" binding:"max=500,dive"`
}

func (in *Input) normalize() error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Scope == "" {
		in.Scope = model.ScopeGlobal
	}
	fields := map[string]string{}
	if in.Name == "" {
		fields["name"] = "required"
	}
	switch {
	case in.Scope == model.ScopeProject && !ValidID(in.ProjectID):
		fields["project_id"] = "required"
	case in.Scope == model.ScopeGlobal && in.ProjectID != "":
		fields["project_id"] = "global_role"
	}
	if in.KeycloakRole != "" && in.Scope != model.ScopeGlobal {
		fields["keycloak_role"] = "global_role_only"
	}
	if err := problem.Invalid(fields); err != nil {
		return err
	}
	return ValidateGrants(in.Grants, in.ProjectID)
}

func conflict(err error) error {
	if errors.Is(err, eventstore.ErrConcurrency) {
		return problem.Conflict("concurrent_modification", "the resource changed, retry")
	}
	return problem.Internal(err)
}

func notFound() error { return problem.NotFound("role_not_found", "role not found") }
