// Package clients calls the services borrowing depends on: inventory, members, files and vision.
package clients

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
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

// Members reads the member directory as the caller.
type Members struct{ client *svcclient.Client }

// NewMembers returns a client of the members service at baseURL.
func NewMembers(baseURL string) *Members {
	return &Members{newClient("members", baseURL, timeout, svcclient.Caller)}
}

// Name returns the display name of a member, or svcclient.ErrNotFound when they are unknown, deleted
// or erased.
func (m *Members) Name(ctx context.Context, id string) (string, error) {
	var out struct {
		Items []struct {
			ID          string `json:"id"`
			DisplayName string `json:"display_name"`
		} `json:"items"`
	}
	if err := m.client.Call(ctx, http.MethodGet, "/v1/members/directory?limit=1&ids="+url.QueryEscape(id), nil, &out); err != nil {
		return "", err
	}
	for _, it := range out.Items {
		if it.ID == id && it.DisplayName != "" {
			return it.DisplayName, nil
		}
	}
	return "", svcclient.ErrNotFound
}

// SignedFiles deletes signed copies as the borrowing service: no user may.
type SignedFiles struct {
	// client is nil without signer: nothing could be signed either.
	client *svcclient.Client
}

// NewSignedFiles returns a client of the files service at baseURL; a nil signer disables it.
func NewSignedFiles(baseURL string, signer *principal.Signer) *SignedFiles {
	if signer == nil {
		return &SignedFiles{}
	}
	return &SignedFiles{newClient("files", baseURL, timeout, svcclient.Service(signer, "borrowing"))}
}

// Delete deletes a file.
func (f *SignedFiles) Delete(ctx context.Context, id string) error {
	if f.client == nil {
		return problem.Unavailable("signed copies cannot be deleted without PRINCIPAL_SIGNING_KEY")
	}
	return f.client.Call(ctx, http.MethodDelete, "/v1/files/"+url.PathEscape(id), nil, nil)
}
