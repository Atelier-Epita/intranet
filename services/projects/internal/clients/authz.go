// Package clients calls the services projects depends on: authz (project roles, with the
// service identity) and inventory (project costs, with the caller principal).
package clients

import (
	"context"
	"net/http"
	"net/url"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
)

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

// Authz calls the authz REST API as the projects service principal.
type Authz struct{ api *svcclient.Client }

// NewAuthz returns a client of the authz service at baseURL.
func NewAuthz(baseURL string, signer principal.TokenSigner) *Authz {
	return &Authz{svcclient.New("authorization service", baseURL, svcclient.Service(signer, "projects"))}
}

func projectPath(site, projectID, rest string) string {
	return "/v1/authz/projects/" + url.PathEscape(projectID) + rest + "?site=" + url.QueryEscape(site)
}

// ProjectRoles returns the roles of a project (first 200, enough for the default roles lookup).
func (a *Authz) ProjectRoles(ctx context.Context, site, projectID string) ([]Role, error) {
	var page struct {
		Items []Role `json:"items"`
	}
	err := a.api.Call(ctx, http.MethodGet, projectPath(site, projectID, "/roles")+"&limit=200", nil, &page)
	return page.Items, err
}

// CreateProjectRole creates a project role.
func (a *Authz) CreateProjectRole(ctx context.Context, site, projectID string, in RoleInput) (Role, error) {
	var r Role
	err := a.api.Call(ctx, http.MethodPost, projectPath(site, projectID, "/roles"), in, &r)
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
	return a.api.Call(ctx, http.MethodPost, projectPath(site, projectID, "/roles/"+url.PathEscape(roleID)+"/assignments"), body, nil)
}

// DeleteProjectRole deletes a project role.
func (a *Authz) DeleteProjectRole(ctx context.Context, site, projectID, roleID string) error {
	return a.api.Call(ctx, http.MethodDelete, projectPath(site, projectID, "/roles/"+url.PathEscape(roleID)), nil, nil)
}

// Role returns any role by ID.
func (a *Authz) Role(ctx context.Context, roleID string) (Role, error) {
	var r Role
	err := a.api.Call(ctx, http.MethodGet, "/v1/authz/roles/"+url.PathEscape(roleID), nil, &r)
	return r, err
}
