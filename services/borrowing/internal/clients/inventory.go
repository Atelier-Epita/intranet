package clients

import (
	"context"
	"net/http"
	"net/url"
	"strings"
)

// StatusAvailable is the inventory status of an item that can be borrowed.
const StatusAvailable = "disponible"

// Item is the subset of an inventory item borrowing needs.
type Item struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	SiteID    string `json:"site_id"`
	Status    string `json:"status"`
	ShortCode string `json:"short_code"`
}

// Inventory reads items with the caller principal.
type Inventory struct {
	BaseURL string
	HTTP    *http.Client
}

func (i *Inventory) get(ctx context.Context, path string) (Item, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(i.BaseURL, "/")+path, nil)
	if err != nil {
		return Item{}, err
	}
	forward(ctx, req)
	var it Item
	err = doJSON(i.HTTP, req, "inventory", &it)
	return it, err
}

// Item returns an item by ID.
func (i *Inventory) Item(ctx context.Context, id string) (Item, error) {
	return i.get(ctx, "/v1/inventory/items/"+url.PathEscape(id))
}

// Resolve returns the item labelled with a short code.
func (i *Inventory) Resolve(ctx context.Context, code string) (Item, error) {
	return i.get(ctx, "/v1/inventory/resolve/"+url.PathEscape(code))
}
