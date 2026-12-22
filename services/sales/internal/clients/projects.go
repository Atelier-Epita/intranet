package clients

import (
	"context"
	"net/http"
	"net/url"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
)

// Projects creates the project of an order and its needs, and removes the project again when the
// production items cannot be stored.
type Projects struct{ peer }

// NewProjects returns a client of the projects API at base.
func NewProjects(base string) *Projects {
	return &Projects{newPeer("projects", base, "projects permission required",
		refusal([2]string{"project_not_found", "project not found"}, [2]string{"project_rejected", "projects refused the project"}))}
}

// create posts body and returns the ID of the created resource.
func (p *Projects) create(ctx context.Context, path string, body any) (string, error) {
	var out struct {
		ID string `json:"id"`
	}
	err := p.call(ctx, http.MethodPost, path, body, &out)
	if err == nil && out.ID == "" {
		err = problem.BadGateway("projects answered without an ID")
	}
	return out.ID, err
}

// Create creates a project and returns its ID.
func (p *Projects) Create(ctx context.Context, in production.ProjectInput) (string, error) {
	return p.create(ctx, "/v1/projects", struct {
		production.ProjectInput
		Tags []string `json:"tags"`
	}{in, []string{"vente"}})
}

// Delete removes a project.
func (p *Projects) Delete(ctx context.Context, id string) error {
	return p.call(ctx, http.MethodDelete, "/v1/projects/"+url.PathEscape(id), nil, nil)
}

// CreateNeed adds a need to a project and returns its ID.
func (p *Projects) CreateNeed(ctx context.Context, projectID string, in production.NeedInput) (string, error) {
	return p.create(ctx, "/v1/projects/"+url.PathEscape(projectID)+"/needs", in)
}
