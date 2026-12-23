// Package clients calls the services borrowing depends on: inventory and vision.
package clients

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/svcclient"
)

const timeout = 30 * time.Second

func newClient(name, baseURL string, timeout time.Duration, token svcclient.Token) *svcclient.Client {
	c := svcclient.New(name, baseURL, token)
	c.HTTP.Timeout = timeout
	return c
}

// StatusAvailable is the inventory status of an item that can be borrowed.
const StatusAvailable = "available"

// Item is the subset of an inventory item borrowing needs.
type Item struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	SiteID    string `json:"site_id"`
	Status    string `json:"status"`
	ShortCode string `json:"short_code"`
}

// Inventory reads items as the caller.
type Inventory struct{ client *svcclient.Client }

// NewInventory returns a client of the inventory service at baseURL.
func NewInventory(baseURL string) *Inventory {
	return &Inventory{newClient("inventory", baseURL, timeout, svcclient.Caller)}
}

// Item returns an item by ID.
func (i *Inventory) Item(ctx context.Context, id string) (it Item, err error) {
	err = i.client.Call(ctx, http.MethodGet, "/v1/inventory/items/"+url.PathEscape(id), nil, &it)
	return it, err
}

// Resolve returns the item labelled with a short code.
func (i *Inventory) Resolve(ctx context.Context, code string) (it Item, err error) {
	err = i.client.Call(ctx, http.MethodGet, "/v1/inventory/resolve/"+url.PathEscape(code), nil, &it)
	return it, err
}
