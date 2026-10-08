package sources

import (
	"encoding/json"
	"net/url"

	"github.com/Atelier-Epita/intranet/services/search/internal/config"
	"github.com/Atelier-Epita/intranet/services/search/internal/model"
)

// listLimit is the page size of the backfill (capped by each service).
const listLimit = "?limit=200"

func byID(base, path string) func(string) string {
	return func(id string) string { return join(base, path+url.PathEscape(id)) }
}

// directoryEntry picks the member card of a directory page resolving one ID (nil when absent).
func directoryEntry(raw json.RawMessage) (json.RawMessage, error) {
	var p page[json.RawMessage]
	if err := json.Unmarshal(raw, &p); err != nil || len(p.Items) == 0 {
		return nil, nil //nolint:nilerr // a malformed or empty page means "not indexed".
	}
	return p.Items[0], nil
}

// Registry returns the source of every indexed type.
func Registry(u config.Upstreams) map[string]Source {
	fin := func(typ, apiPath, webPath string, conv func(string, string) func(json.RawMessage) (model.Document, bool)) Source {
		return Source{Type: typ, one: byID(u.Finance, apiPath+"/"), list: join(u.Finance, apiPath+listLimit), convert: conv(typ, webPath)}
	}
	out := []Source{
		{Type: model.TypeMember, convert: member, unwrap: directoryEntry,
			one:  func(id string) string { return join(u.Members, "/v1/members/directory?ids="+url.QueryEscape(id)) },
			list: join(u.Members, "/v1/members/directory?limit=50")},
		{Type: model.TypeItem, convert: item, one: byID(u.Inventory, "/v1/inventory/items/"),
			list: join(u.Inventory, "/v1/inventory/items"+listLimit)},
		{Type: model.TypeLocation, convert: location, one: byID(u.Inventory, "/v1/inventory/locations/"),
			list: join(u.Inventory, "/v1/inventory/locations"+listLimit)},
		{Type: model.TypeEvent, convert: event, one: byID(u.Events, "/v1/events/"),
			list: join(u.Events, "/v1/events"+listLimit)},
		{Type: model.TypeProject, convert: project, one: byID(u.Projects, "/v1/projects/"),
			list: join(u.Projects, "/v1/projects"+listLimit)},
		{Type: model.TypeSheet, convert: sheet, one: byID(u.Borrowing, "/v1/borrowing/sheets/"),
			list: join(u.Borrowing, "/v1/borrowing/sheets"+listLimit)},
		fin(model.TypeCustomer, "/v1/finance/customers", "/app/finance/customers/", party),
		fin(model.TypeSupplier, "/v1/finance/suppliers", "/app/finance/suppliers/", party),
		fin(model.TypeQuote, "/v1/finance/quotes", "/app/finance/quotes/", document),
		fin(model.TypeInvoice, "/v1/finance/invoices", "/app/finance/invoices/", document),
		{Type: model.TypePurchase, convert: purchase, one: byID(u.Finance, "/v1/finance/purchases/"),
			list: join(u.Finance, "/v1/finance/purchases"+listLimit)},
	}
	m := map[string]Source{}
	for _, s := range out {
		m[s.Type] = s
	}
	return m
}
