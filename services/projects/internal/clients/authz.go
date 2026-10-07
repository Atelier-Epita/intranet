package clients

import (
	"context"
	"net/http"
	"net/url"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// ServiceID is the subject of the projects service principal.
const ServiceID = "projects"

// Grant gives a permission on an ARN pattern.
type Grant struct {
	Permission string `json:"permission"`
	Resource   string `json:"resource"`
}

// Role is the subset of an authz role projects uses.
type Role struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Scope     string  `json:"scope"`
	ProjectID string  `json:"project_id,omitempty"`
	Grants    []Grant `json:"grants"`
}

// RoleInput is the body of a project role creation.
type RoleInput struct {
	Name        string  `json:"name"`
	Description string  `json:"description,omitempty"`
	Grants      []Grant `json:"grants"`
}

// Signer issues principal tokens.
type Signer interface {
	Sign(p principal.Principal) (string, error)
}

// Authz calls the authz REST API as the projects service principal.
type Authz struct {
	BaseURL string
	HTTP    *http.Client
	Signer  Signer
}

func (a *Authz) do(ctx context.Context, method, path string, in, out any) error {
	tok, err := a.Signer.Sign(principal.Principal{ID: ServiceID, Kind: principal.KindService,
		RequestID: principal.FromContext(ctx).RequestID})
	if err != nil {
		return problem.Internal(err)
	}
	return call(ctx, a.HTTP, "authorization service", method, join(a.BaseURL, path), tok, in, out)
}

func projectPath(site, projectID, rest string) string {
	return "/v1/authz/projects/" + url.PathEscape(projectID) + rest + "?site=" + url.QueryEscape(site)
}

// ProjectRoles returns the roles of a project (first 200, enough for the default roles lookup).
func (a *Authz) ProjectRoles(ctx context.Context, site, projectID string) ([]Role, error) {
	var page struct {
		Items []Role `json:"items"`
	}
	err := a.do(ctx, http.MethodGet, projectPath(site, projectID, "/roles")+"&limit=200", nil, &page)
	return page.Items, err
}

// CreateProjectRole creates a project role.
func (a *Authz) CreateProjectRole(ctx context.Context, site, projectID string, in RoleInput) (Role, error) {
	var r Role
	err := a.do(ctx, http.MethodPost, projectPath(site, projectID, "/roles"), in, &r)
	return r, err
}

type subject struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

// AssignProjectRole assigns a project role to users (existing assignments are kept).
func (a *Authz) AssignProjectRole(ctx context.Context, site, projectID, roleID string, userIDs []string) error {
	body := struct {
		Subjects []subject `json:"subjects"`
	}{}
	for _, id := range userIDs {
		body.Subjects = append(body.Subjects, subject{Kind: "user", ID: id})
	}
	return a.do(ctx, http.MethodPost, projectPath(site, projectID, "/roles/"+url.PathEscape(roleID)+"/assignments"), body, nil)
}

// DeleteProjectRole deletes a project role.
func (a *Authz) DeleteProjectRole(ctx context.Context, site, projectID, roleID string) error {
	return a.do(ctx, http.MethodDelete, projectPath(site, projectID, "/roles/"+url.PathEscape(roleID)), nil, nil)
}

// Role returns any role by ID.
func (a *Authz) Role(ctx context.Context, roleID string) (Role, error) {
	var r Role
	err := a.do(ctx, http.MethodGet, "/v1/authz/roles/"+url.PathEscape(roleID), nil, &r)
	return r, err
}
