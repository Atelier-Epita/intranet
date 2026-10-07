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

// ValidateGrants checks every grant. When projectID is set, grants are restricted to project
// permissions on that project.
func ValidateGrants(grants []model.Grant, projectID string) error {
	if len(grants) > MaxGrants {
		return problem.Validation(map[string]string{"grants": "max"})
	}
	fields := map[string]string{}
	for i, g := range grants {
		key := fmt.Sprintf("grants.%d", i)
		p, ok := catalog.Get(g.Permission)
		if !ok {
			fields[key+".permission"] = "unknown_permission"
			continue
		}
		t, err := schema.Resolve(p, g.Resource)
		if err != nil {
			fields[key+".resource"] = "invalid_pattern"
			continue
		}
		if projectID != "" && (p.Scope != catalog.Project || t.Project != projectID) {
			fields[key] = "project_permission_required"
		}
	}
	if len(fields) > 0 {
		return problem.Validation(fields)
	}
	return nil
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
	if len(fields) > 0 {
		return problem.Validation(fields)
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
