// Package salesapi reads the sales service.
package salesapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/services/projects/internal/production"
)

// maxPlan bounds the plan of an order, whose lines carry personalised texts.
const maxPlan = 16 << 20

// Client reads what orders ask to produce.
type Client struct{ api *svcclient.Client }

func newClient(baseURL string, token svcclient.Token) *Client {
	c := svcclient.New("sales", baseURL, token)
	c.MaxBody = maxPlan
	return &Client{c}
}

// New returns a client of the sales service at baseURL using the caller principal, so that a
// sync needs the permission to read the order.
func New(baseURL string) *Client { return newClient(baseURL, svcclient.Caller) }

// NewImport returns a client of the sales service at baseURL using the service principal, for the
// import of the production sales used to own.
func NewImport(baseURL string, signer principal.TokenSigner) *Client {
	return newClient(baseURL, svcclient.Service(signer, "projects"))
}

// Plan returns the production plan of an order.
func (s *Client) Plan(ctx context.Context, orderID string) (production.Plan, error) {
	var out production.Plan
	err := s.api.Call(ctx, http.MethodGet, "/v1/sales/orders/"+url.PathEscape(orderID)+"/plan", nil, &out)
	switch {
	case errors.Is(err, svcclient.ErrForbidden):
		return out, problem.Forbidden("reading the order needs sales.order.read").WithCode("order_forbidden")
	case errors.Is(err, svcclient.ErrNotFound):
		return out, problem.NotFound("order_not_found", "the order of the project does not exist")
	case svcclient.Status(err) >= 400 && svcclient.Status(err) < 500 && svcclient.Status(err) != http.StatusTooManyRequests:
		return out, problem.Conflict("order_rejected", "sales refused to plan the order")
	}
	return out, err
}

// Legacy returns a page of the production documents still stored by sales, and the cursor of the next
// one ("" at the end).
func (s *Client) Legacy(ctx context.Context, collection, after string, limit int) ([]json.RawMessage, string, error) {
	var out struct {
		Items []json.RawMessage `json:"items"`
		Next  string            `json:"next"`
	}
	q := url.Values{"collection": {collection}, "after": {after}, "limit": {strconv.Itoa(limit)}}
	err := s.api.Call(ctx, http.MethodGet, "/internal/v1/production/legacy?"+q.Encode(), nil, &out)
	return out.Items, out.Next, err
}
