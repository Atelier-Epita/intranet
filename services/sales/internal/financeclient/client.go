// Package financeclient calls finance on behalf of the caller (its principal token is
// forwarded, so finance applies the caller's own permissions): customer checks and the creation
// of the quotes and invoices generated from orders.
package financeclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/purchasing"
)

const maxJSON = 1 << 20

// Client is the finance client.
type Client struct {
	Base string
	HTTP *http.Client
}

// New returns a client of the finance API at base.
func New(base string) *Client {
	return &Client{Base: strings.TrimRight(base, "/"), HTTP: &http.Client{Timeout: 15 * time.Second}}
}

var (
	_ order.Finance        = (*Client)(nil)
	_ purchasing.Purchases = (*Client)(nil)
)

// Purchase reads a purchase (finance applies the caller's permissions: the requester or a reader).
func (c *Client) Purchase(ctx context.Context, id string) (purchasing.PurchaseInfo, error) {
	var out struct {
		ID     string `json:"id"`
		Title  string `json:"title"`
		Status string `json:"status"`
		Totals struct {
			NetCents int64 `json:"net_cents"`
		} `json:"totals"`
	}
	if err := c.call(ctx, http.MethodGet, "/v1/finance/purchases/"+url.PathEscape(id), nil, &out); err != nil {
		return purchasing.PurchaseInfo{}, err
	}
	return purchasing.PurchaseInfo{ID: out.ID, Title: out.Title, Status: out.Status, NetCents: out.Totals.NetCents}, nil
}

// CheckCustomer fails with a 404 problem when the customer does not exist.
func (c *Client) CheckCustomer(ctx context.Context, id string) error {
	return c.call(ctx, http.MethodGet, "/v1/finance/customers/"+url.PathEscape(id), nil, nil)
}

type doc struct {
	ID     string `json:"id"`
	Number string `json:"number"`
	Status string `json:"status"`
	Totals struct {
		GrossCents int64 `json:"gross_cents"`
	} `json:"totals"`
}

func (c *Client) create(ctx context.Context, path string, in order.DocInput) (order.Doc, error) {
	var out doc
	if err := c.call(ctx, http.MethodPost, path, in, &out); err != nil {
		if problem.From(err).Status == http.StatusNotFound {
			return order.Doc{}, problem.BadGateway("finance answered not found").Wrap(err)
		}
		return order.Doc{}, err
	}
	return order.Doc{ID: out.ID, Number: out.Number, Status: out.Status, GrossCents: out.Totals.GrossCents}, nil
}

// CreateQuote creates a draft quote.
func (c *Client) CreateQuote(ctx context.Context, in order.DocInput) (order.Doc, error) {
	return c.create(ctx, "/v1/finance/quotes", in)
}

// CreateInvoice creates a draft invoice.
func (c *Client) CreateInvoice(ctx context.Context, in order.DocInput) (order.Doc, error) {
	return c.create(ctx, "/v1/finance/invoices", in)
}

func (c *Client) call(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return problem.Internal(err)
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.Base+path, body)
	if err != nil {
		return problem.Internal(err)
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if tok := principal.TokenFromContext(ctx); tok != "" {
		req.Header.Set(principal.Header, tok)
	}
	if rid := principal.FromContext(ctx).RequestID; rid != "" {
		req.Header.Set("X-Request-Id", rid)
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return problem.Unavailable("finance unavailable").Wrap(err)
	}
	defer func() { _ = res.Body.Close() }()
	if err := statusErr(res); err != nil {
		return err
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, maxJSON)).Decode(out); err != nil {
		return problem.BadGateway("finance answered an invalid body").Wrap(err)
	}
	return nil
}

// statusErr maps a finance answer to an error: missing finance permissions are forbidden, its
// rejections (validation, conflicts) come back as finance_rejected with their fields.
func statusErr(res *http.Response) error {
	s := res.StatusCode
	switch {
	case s >= 200 && s < 300:
		return nil
	case s == http.StatusNotFound:
		return problem.NotFound("finance_not_found", "finance resource not found")
	case s == http.StatusForbidden || s == http.StatusUnauthorized:
		return problem.Forbidden("finance permission required")
	case s == http.StatusTooManyRequests || s >= 500:
		return problem.Unavailable("finance unavailable").Wrap(fmt.Errorf("status %d", s))
	}
	var p problem.Problem
	_ = json.NewDecoder(io.LimitReader(res.Body, maxJSON)).Decode(&p)
	out := problem.Conflict("finance_rejected", "finance refused the document")
	if p.Code != "" {
		out.Detail = p.Code
	}
	out.Fields = p.Fields
	return out
}
