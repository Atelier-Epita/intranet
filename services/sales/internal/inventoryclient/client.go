// Package inventoryclient calls inventory on behalf of the caller (its principal token is
// forwarded, so inventory applies the caller's own permissions) to hold, release and consume the
// stock of the items sold by orders.
package inventoryclient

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
	"github.com/Atelier-Epita/intranet/services/sales/internal/stock"
)

const maxJSON = 1 << 20

// Client is the inventory client.
type Client struct {
	Base string
	HTTP *http.Client
}

// New returns a client of the inventory API at base.
func New(base string) *Client {
	return &Client{Base: strings.TrimRight(base, "/"), HTTP: &http.Client{Timeout: 15 * time.Second}}
}

var _ stock.Inventory = (*Client)(nil)

func path(item, action string) string {
	return "/v1/inventory/items/" + url.PathEscape(item) + "/reservations" + action
}

// Reserve sets the reservation of key, holding what is available when the stock is short.
func (c *Client) Reserve(ctx context.Context, item, key string, quantity float64, reason string) (stock.Held, error) {
	var out stock.Held
	err := c.call(ctx, path(item, ""), map[string]any{"key": key, "quantity": quantity, "reason": reason, "partial": true}, &out)
	return out, err
}

// Release ends the reservation of key without a movement.
func (c *Client) Release(ctx context.Context, item, key string) error {
	return c.call(ctx, path(item, "/release"), map[string]string{"key": key}, nil)
}

// Consume takes the held quantity out of the stock; a reservation that is not there is not an error.
func (c *Client) Consume(ctx context.Context, item, key, reason string) error {
	err := c.call(ctx, path(item, "/consume"), map[string]string{"key": key, "reason": reason}, nil)
	if p := problem.From(err); err != nil && p.Code == "reservation_not_found" {
		return nil
	}
	return err
}

func (c *Client) call(ctx context.Context, path string, in, out any) error {
	b, err := json.Marshal(in)
	if err != nil {
		return problem.Internal(err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Base+path, bytes.NewReader(b))
	if err != nil {
		return problem.Internal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if tok := principal.TokenFromContext(ctx); tok != "" {
		req.Header.Set(principal.Header, tok)
	}
	if rid := principal.FromContext(ctx).RequestID; rid != "" {
		req.Header.Set("X-Request-Id", rid)
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return problem.Unavailable("inventory unavailable").Wrap(err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode >= 300 {
		return statusErr(res)
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, maxJSON)).Decode(out); err != nil {
		return problem.BadGateway("inventory answered an invalid body").Wrap(err)
	}
	return nil
}

// statusErr maps an inventory answer: its problem code is kept (item_not_found, not_consumable,
// reservation_not_found), missing permissions are forbidden.
func statusErr(res *http.Response) error {
	var p problem.Problem
	_ = json.NewDecoder(io.LimitReader(res.Body, maxJSON)).Decode(&p)
	switch s := res.StatusCode; {
	case s == http.StatusForbidden || s == http.StatusUnauthorized:
		return problem.Forbidden("inventory refused the stock reservation")
	case s == http.StatusNotFound:
		return problem.NotFound(orDefault(p.Code, "inventory_not_found"), "inventory resource not found")
	case s == http.StatusTooManyRequests || s >= 500:
		return problem.Unavailable("inventory unavailable").Wrap(fmt.Errorf("status %d", s))
	}
	return problem.Conflict(orDefault(p.Code, "inventory_rejected"), "inventory rejected the request")
}

func orDefault(s, d string) string {
	if s != "" {
		return s
	}
	return d
}
