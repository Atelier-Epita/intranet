package clients

import (
	"context"
	"net/http"
	"net/url"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Item is the subset of an inventory item devices uses.
type Item struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	SiteID string `json:"site_id"`
	Unit   string `json:"unit"`
}

// Movement is a stock movement sent to inventory.
type Movement struct {
	Type      string  `json:"type"`
	Quantity  float64 `json:"quantity"`
	Reason    string  `json:"reason,omitempty"`
	ProjectID string  `json:"project_id,omitempty"`
	Reference string  `json:"reference"`
}

// Inventory calls the inventory REST API, with the caller principal (forwarded token) or the
// devices service principal.
type Inventory struct {
	BaseURL string
	HTTP    *http.Client
	Signer  Signer
}

// token returns the forwarded caller token, or a service token when asService or without caller.
func (i *Inventory) token(ctx context.Context, asService bool) (string, error) {
	if t := principal.TokenFromContext(ctx); t != "" && !asService {
		return t, nil
	}
	t, err := ServiceToken(i.Signer, ctx)
	if err != nil {
		return "", problem.Internal(err)
	}
	return t, nil
}

func itemPath(id, rest string) string { return "/v1/inventory/items/" + url.PathEscape(id) + rest }

// Item returns an item (service principal).
func (i *Inventory) Item(ctx context.Context, id string) (Item, error) {
	var out Item
	tok, err := i.token(ctx, true)
	if err == nil {
		err = callJSON(ctx, i.HTTP, "inventory", http.MethodGet, join(i.BaseURL, itemPath(id, "")), tok, nil, &out)
	}
	return out, err
}

// Move posts a stock movement, as the caller unless asService.
func (i *Inventory) Move(ctx context.Context, itemID string, m Movement, asService bool) error {
	tok, err := i.token(ctx, asService)
	if err != nil {
		return err
	}
	return callJSON(ctx, i.HTTP, "inventory", http.MethodPost, join(i.BaseURL, itemPath(itemID, "/movements")), tok, m, nil)
}

// HasMovement reports whether one of the latest 200 movements of the item carries reference
// (service principal).
func (i *Inventory) HasMovement(ctx context.Context, itemID, reference string) (bool, error) {
	tok, err := i.token(ctx, true)
	if err != nil {
		return false, err
	}
	var page struct {
		Items []struct {
			Reference string `json:"reference"`
		} `json:"items"`
	}
	if err := callJSON(ctx, i.HTTP, "inventory", http.MethodGet, join(i.BaseURL, itemPath(itemID, "/movements?limit=200")), tok, nil, &page); err != nil {
		return false, err
	}
	for _, m := range page.Items {
		if m.Reference == reference {
			return true, nil
		}
	}
	return false, nil
}

// LabelSVG renders the label of an item (service principal).
func (i *Inventory) LabelSVG(ctx context.Context, itemID, template string) ([]byte, error) {
	tok, err := i.token(ctx, true)
	if err != nil {
		return nil, err
	}
	path := itemPath(itemID, "/label.svg")
	if template != "" {
		path += "?template=" + url.QueryEscape(template)
	}
	return call(ctx, i.HTTP, "inventory", http.MethodGet, join(i.BaseURL, path), tok, nil)
}
