package clients

import (
	"context"
	"net/http"
	"net/url"

	"github.com/Atelier-Epita/intranet/pkg/principal"
)

// CostLine is the consumption of one consumable by a project.
type CostLine struct {
	ItemID   string  `json:"item_id"`
	Name     string  `json:"name,omitempty"`
	Unit     string  `json:"unit"`
	Quantity float64 `json:"quantity"`
	Cost     float64 `json:"cost"`
}

// Costs is the inventory consumption of a project (amounts in euros).
type Costs struct {
	ProjectID string     `json:"project_id"`
	Currency  string     `json:"currency"`
	Total     float64    `json:"total"`
	Lines     []CostLine `json:"lines"`
}

// Inventory reads inventory with the caller principal.
type Inventory struct {
	BaseURL string
	HTTP    *http.Client
}

// ProjectCosts returns the consumable cost of a project.
func (i *Inventory) ProjectCosts(ctx context.Context, projectID string) (Costs, error) {
	var out Costs
	err := call(ctx, i.HTTP, "inventory", http.MethodGet,
		join(i.BaseURL, "/v1/inventory/projects/"+url.PathEscape(projectID)+"/costs"),
		principal.TokenFromContext(ctx), nil, &out)
	return out, err
}
