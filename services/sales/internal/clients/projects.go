package clients

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/purchasing"
	"github.com/Atelier-Epita/intranet/services/sales/internal/stock"
)

// projectsTimeout leaves the time to create thousands of items.
const projectsTimeout = time.Minute

// Projects creates the project of an order, its production and its needs, and reads its items.
type Projects struct{ peer }

// NewProjects returns a client of the projects API at base.
func NewProjects(base string) *Projects {
	p := newPeer("projects", base, "projects permission required",
		refusal([2]string{"project_not_found", "project not found"}, [2]string{"project_rejected", "projects refused the project"}))
	p.http = &http.Client{Timeout: projectsTimeout}
	return &Projects{p}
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

func projectPath(id string) string { return "/v1/projects/" + url.PathEscape(id) }

// Create creates a project and returns its ID.
func (p *Projects) Create(ctx context.Context, in order.ProjectInput) (string, error) {
	return p.create(ctx, "/v1/projects", struct {
		order.ProjectInput
		Tags []string `json:"tags"`
	}{in, []string{"vente"}})
}

// SyncProduction makes a project create the production items of its order.
func (p *Projects) SyncProduction(ctx context.Context, id string) error {
	return p.call(ctx, http.MethodPost, projectPath(id)+"/production/sync", nil, nil)
}

// Delete removes a project.
func (p *Projects) Delete(ctx context.Context, id string) error {
	return p.call(ctx, http.MethodDelete, projectPath(id), nil, nil)
}

// CreateNeed adds a need to a project and returns its ID.
func (p *Projects) CreateNeed(ctx context.Context, projectID string, in stock.NeedInput) (string, error) {
	return p.create(ctx, projectPath(projectID)+"/needs", in)
}

// Item reads a production item.
func (p *Projects) Item(ctx context.Context, id string) (purchasing.Item, error) {
	var it purchasing.Item
	err := p.call(ctx, http.MethodGet, "/v1/projects/items/"+url.PathEscape(id), nil, &it)
	return it, err
}

// itemNode is an item with the ones nested in it.
type itemNode struct {
	purchasing.Item
	Options  []itemNode `json:"options"`
	Children []itemNode `json:"children"`
}

// Items lists the production items of a project, those nested in others included, once each.
func (p *Projects) Items(ctx context.Context, projectID string) ([]purchasing.Item, error) {
	var out []purchasing.Item
	seen := map[string]bool{}
	var add func(list []itemNode)
	add = func(list []itemNode) {
		for _, n := range list {
			if !seen[n.ID] {
				seen[n.ID] = true
				out = append(out, n.Item)
			}
			add(n.Options)
			add(n.Children)
		}
	}
	for cursor := ""; ; {
		var page struct {
			Items      []itemNode `json:"items"`
			NextCursor string     `json:"next_cursor"`
		}
		q := url.Values{"limit": {"200"}}
		if cursor != "" {
			q.Set("cursor", cursor)
		}
		if err := p.call(ctx, http.MethodGet, projectPath(projectID)+"/production/items?"+q.Encode(), nil, &page); err != nil {
			return nil, err
		}
		add(page.Items)
		if page.NextCursor == "" || page.NextCursor == cursor {
			return out, nil
		}
		cursor = page.NextCursor
	}
}
