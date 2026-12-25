// Package clients calls the services devices depends on: authz (device API keys), inventory (items,
// stock movements, labels) and projects (labels).
package clients

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/services/devices/internal/store"
)

// ErrRejected is a 409 or 422 answer (e.g. insufficient stock, not a consumable).
var ErrRejected = errors.New("clients: rejected")

// api calls one service; errors are svcclient ones or ErrRejected.
type api struct{ client *svcclient.Client }

func newAPI(name, baseURL string, timeout time.Duration, token svcclient.Token) api {
	c := svcclient.New(name, baseURL, token)
	c.HTTP.Timeout = timeout
	return api{client: c}
}

func (a api) call(ctx context.Context, method, path string, in, out any) error {
	err := a.client.Call(ctx, method, path, in, out)
	if s := svcclient.Status(err); s == http.StatusConflict || s == http.StatusUnprocessableEntity {
		return fmt.Errorf("%w: status %d", ErrRejected, s)
	}
	return err
}

// labelSVG reads the label served at path.
func (a api) labelSVG(ctx context.Context, path, template string) ([]byte, error) {
	if template != "" {
		path += "?template=" + url.QueryEscape(template)
	}
	var svg []byte
	err := a.call(ctx, http.MethodGet, path, nil, &svg)
	return svg, err
}

// Key is an issued device API key; Secret is only set on creation and rotation.
type Key struct {
	ID     string `json:"id"`
	Prefix string `json:"prefix"`
	Secret string `json:"key"`
}

// Keys manages device API keys through the authz internal API as the devices service principal.
type Keys struct{ authz api }

// NewKeys returns a client of the authz service at baseURL.
func NewKeys(baseURL string, timeout time.Duration, signer principal.TokenSigner) *Keys {
	return &Keys{newAPI("authorization service", baseURL, timeout, svcclient.Service(signer, store.Service))}
}

func keysPath(deviceID string) string {
	return "/internal/v1/devices/" + url.PathEscape(deviceID) + "/api-keys"
}

// Create issues a key for the device.
func (k *Keys) Create(ctx context.Context, deviceID, name string) (Key, error) {
	var out Key
	err := k.authz.call(ctx, http.MethodPost, keysPath(deviceID), map[string]any{"name": name}, &out)
	return out, err
}

// Rotate replaces the secret of a key.
func (k *Keys) Rotate(ctx context.Context, deviceID, keyID string) (Key, error) {
	var out Key
	err := k.authz.call(ctx, http.MethodPost, keysPath(deviceID)+"/"+url.PathEscape(keyID)+"/rotate", nil, &out)
	return out, err
}

// RevokeAll revokes every key of the device.
func (k *Keys) RevokeAll(ctx context.Context, deviceID string) error {
	return k.authz.call(ctx, http.MethodDelete, keysPath(deviceID), nil, nil)
}

// Item is the subset of an inventory item devices uses.
type Item struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	Unit      string `json:"unit"`
	SiteID    string `json:"site_id"`
	ProjectID string `json:"project_id"`
}

// Movement is a stock movement sent to inventory.
type Movement struct {
	Type      string  `json:"type"`
	Quantity  float64 `json:"quantity"`
	Reason    string  `json:"reason,omitempty"`
	ProjectID string  `json:"project_id,omitempty"`
	Reference string  `json:"reference"`
}

// Inventory reads items, movements and labels as the devices service principal and posts movements
// as the caller.
type Inventory struct{ service, caller api }

// NewInventory returns a client of the inventory service at baseURL.
func NewInventory(baseURL string, timeout time.Duration, signer principal.TokenSigner) *Inventory {
	service := svcclient.Service(signer, store.Service)
	caller := func(ctx context.Context) (string, error) {
		if tok := principal.TokenFromContext(ctx); tok != "" {
			return tok, nil
		}
		return service(ctx)
	}
	return &Inventory{service: newAPI("inventory", baseURL, timeout, service), caller: newAPI("inventory", baseURL, timeout, caller)}
}

func itemPath(id string) string { return "/v1/inventory/items/" + url.PathEscape(id) }

// Item returns an item.
func (i *Inventory) Item(ctx context.Context, id string) (Item, error) {
	var out Item
	err := i.service.call(ctx, http.MethodGet, itemPath(id), nil, &out)
	return out, err
}

// Move posts a stock movement as the caller, or as the service in background jobs (no caller token).
func (i *Inventory) Move(ctx context.Context, itemID string, m Movement) error {
	return i.caller.call(ctx, http.MethodPost, itemPath(itemID)+"/movements", m, nil)
}

// HasMovement reports whether one of the latest 200 movements of the item carries reference.
func (i *Inventory) HasMovement(ctx context.Context, itemID, reference string) (bool, error) {
	var page struct {
		Items []struct {
			Reference string `json:"reference"`
		} `json:"items"`
	}
	if err := i.service.call(ctx, http.MethodGet, itemPath(itemID)+"/movements?limit=200", nil, &page); err != nil {
		return false, err
	}
	for _, m := range page.Items {
		if m.Reference == reference {
			return true, nil
		}
	}
	return false, nil
}

// LabelSVG renders the label of an item.
func (i *Inventory) LabelSVG(ctx context.Context, itemID, template string) ([]byte, error) {
	return i.service.labelSVG(ctx, itemPath(itemID)+"/label.svg", template)
}

// LocationLabels renders the labels of locations.
type LocationLabels struct{ *Inventory }

// LabelSVG renders the label of a location.
func (l LocationLabels) LabelSVG(ctx context.Context, locationID, template string) ([]byte, error) {
	return l.service.labelSVG(ctx, "/v1/inventory/locations/"+url.PathEscape(locationID)+"/label.svg", template)
}

// Projects renders the labels of production items as the devices service principal.
type Projects struct{ service api }

// NewProjects returns a client of the projects service at baseURL.
func NewProjects(baseURL string, timeout time.Duration, signer principal.TokenSigner) *Projects {
	return &Projects{newAPI("projects", baseURL, timeout, svcclient.Service(signer, store.Service))}
}

// LabelSVG renders the label of a production item.
func (p *Projects) LabelSVG(ctx context.Context, itemID, template string) ([]byte, error) {
	return p.service.labelSVG(ctx, "/v1/projects/items/"+url.PathEscape(itemID)+"/label.svg", template)
}
