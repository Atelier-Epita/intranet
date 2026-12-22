// Package sources reads the indexed resources from their owning services with the search service
// principal and turns them into search documents (no private PII).
package sources

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/services/search/internal/config"
	"github.com/Atelier-Epita/intranet/services/search/internal/model"
)

// maxAnswer bounds the answers read: list pages may hold hundreds of full resources.
const maxAnswer = 8 << 20

// page is a list endpoint answer.
type page struct {
	Items      []json.RawMessage `json:"items"`
	NextCursor string            `json:"next_cursor"`
}

// source reads one resource type.
type source struct {
	api *svcclient.Client
	// one is the path of a resource, completed by its ID; list is the path of the list.
	one, list string
	// directory sources answer a list page to a read by ID.
	directory bool
	convert   converter
}

// Sources reads the resources of every indexed type.
type Sources map[string]source

// New returns the sources of every indexed type; timeout bounds each call.
func New(u config.Upstreams, signer principal.TokenSigner, timeout time.Duration) Sources {
	client := func(baseURL string) *svcclient.Client {
		c := svcclient.New("upstream service", baseURL, svcclient.Service(signer, model.Service))
		c.HTTP.Timeout, c.MaxBody = timeout, maxAnswer
		return c
	}
	// The page size is capped by each service.
	rest := func(api *svcclient.Client, path string, conv converter) source {
		return source{api: api, one: path + "/", list: path + "?limit=200", convert: conv}
	}
	inventory, finance := client(u.Inventory), client(u.Finance)
	return Sources{
		model.TypeMember: {api: client(u.Members), one: "/v1/members/directory?ids=", list: "/v1/members/directory?limit=50",
			directory: true, convert: convert(member)},
		model.TypeItem:     rest(inventory, "/v1/inventory/items", convert(item)),
		model.TypeLocation: rest(inventory, "/v1/inventory/locations", convert(location)),
		model.TypeEvent:    rest(client(u.Events), "/v1/events", convert(event)),
		model.TypeProject:  rest(client(u.Projects), "/v1/projects", convert(project)),
		model.TypeSheet:    rest(client(u.Borrowing), "/v1/borrowing/sheets", convert(sheet)),
		model.TypeCustomer: rest(finance, "/v1/finance/customers", party(model.TypeCustomer, "/app/finance/customers/")),
		model.TypeSupplier: rest(finance, "/v1/finance/suppliers", party(model.TypeSupplier, "/app/finance/suppliers/")),
		model.TypeQuote:    rest(finance, "/v1/finance/quotes", document(model.TypeQuote, "/app/finance/quotes/")),
		model.TypeInvoice:  rest(finance, "/v1/finance/invoices", document(model.TypeInvoice, "/app/finance/invoices/")),
		model.TypePurchase: rest(finance, "/v1/finance/purchases", convert(purchase)),
	}
}

// Fetch returns the current document of a resource; found is false when it is gone or must not be
// indexed.
func (ss Sources) Fetch(ctx context.Context, typ, id string) (d model.Document, found bool, err error) {
	s := ss[typ]
	var raw json.RawMessage
	err = s.api.Call(ctx, http.MethodGet, s.one+url.QueryEscape(id), nil, &raw)
	if errors.Is(err, svcclient.ErrNotFound) || svcclient.Status(err) == http.StatusGone {
		return d, false, nil
	}
	if err != nil {
		return d, false, err
	}
	if s.directory {
		var p page
		if json.Unmarshal(raw, &p) != nil || len(p.Items) == 0 {
			return d, false, nil
		}
		raw = p.Items[0]
	}
	d, ok := s.convert(raw)
	return d, ok && d.ID == id, nil
}

// List returns a page of the documents of a type and the next cursor ("" at the end).
func (ss Sources) List(ctx context.Context, typ, cursor string) ([]model.Document, string, error) {
	s := ss[typ]
	var p page
	if err := s.api.Call(ctx, http.MethodGet, s.list+"&cursor="+url.QueryEscape(cursor), nil, &p); err != nil {
		return nil, "", err
	}
	var out []model.Document
	for _, raw := range p.Items {
		if d, ok := s.convert(raw); ok {
			out = append(out, d)
		}
	}
	return out, p.NextCursor, nil
}
