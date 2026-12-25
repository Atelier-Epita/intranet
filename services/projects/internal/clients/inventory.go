package clients

import (
	"context"
	"net/http"
	"net/url"

	"github.com/Atelier-Epita/intranet/pkg/svcclient"
)

// CostLine is the consumption of one consumable by a project.
type CostLine struct {
	ItemID   string  `json:"item_id"`
	Name     string  `json:"name,omitempty"`
	Unit     string  `json:"unit"`
	Quantity float64 `json:"quantity"`
	// Cost is absent when the caller may not see the unit cost.
	Cost *float64 `json:"cost,omitempty"`
}

// Costs is the inventory consumption of a project (amounts in euros).
type Costs struct {
	ProjectID string     `json:"project_id"`
	Currency  string     `json:"currency"`
	Total     float64    `json:"total"`
	Lines     []CostLine `json:"lines"`
}

// Inventory reads inventory with the caller principal.
type Inventory struct{ api *svcclient.Client }

// NewInventory returns a client of the inventory service at baseURL.
func NewInventory(baseURL string) *Inventory {
	return &Inventory{svcclient.New("inventory", baseURL, svcclient.Caller)}
}

// ProjectCosts returns the consumable cost of a project.
func (i *Inventory) ProjectCosts(ctx context.Context, projectID string) (Costs, error) {
	var out Costs
	err := i.api.Call(ctx, http.MethodGet, "/v1/inventory/projects/"+url.PathEscape(projectID)+"/costs", nil, &out)
	return out, err
}
