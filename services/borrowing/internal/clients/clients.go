// Package clients calls the services borrowing depends on: inventory, files, vision and signatures.
package clients

import (
	"context"
	"net/http"
	"net/url"
	"time"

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

// Files reads files as the caller.
type Files struct{ client, storage *svcclient.Client }

// NewFiles returns a client of the files service at baseURL, downloading at most maxBytes per file.
func NewFiles(baseURL string, maxBytes int64) *Files {
	// Presigned URLs lead to the object storage, which must not receive the principal token.
	storage := newClient("file storage", "", timeout, func(context.Context) (string, error) { return "", nil })
	storage.MaxBody = maxBytes + 1
	return &Files{client: newClient("files", baseURL, timeout, svcclient.Caller), storage: storage}
}

// Owner returns the ARN of the resource a file is attached to.
func (f *Files) Owner(ctx context.Context, id string) (string, error) {
	var out struct {
		Owner string `json:"owner"`
	}
	err := f.client.Call(ctx, http.MethodGet, "/v1/files/"+url.PathEscape(id), nil, &out)
	return out.Owner, err
}

// Download fetches the original variant of a file through a short-lived presigned URL.
func (f *Files) Download(ctx context.Context, id string) ([]byte, error) {
	var u struct {
		URL string `json:"url"`
	}
	if err := f.client.Call(ctx, http.MethodGet, "/v1/files/"+url.PathEscape(id)+"/url?variant=original", nil, &u); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.URL, nil)
	if err != nil {
		return nil, problem.BadGateway("files answered an invalid URL").Wrap(err)
	}
	var data []byte
	if err := f.storage.Do(req, &data); err != nil {
		return nil, err
	}
	if int64(len(data)) >= f.storage.MaxBody {
		return nil, problem.PayloadTooLarge("photo is too large")
	}
	return data, nil
}
