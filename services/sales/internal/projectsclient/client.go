// Package projectsclient calls the projects service on behalf of the caller (its principal token
// is forwarded, so projects applies the caller's own permissions): it creates the project of an
// order and removes it again when the production items cannot be stored.
package projectsclient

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
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
)

const maxJSON = 1 << 20

// Client is the projects client.
type Client struct {
	Base string
	HTTP *http.Client
}

// New returns a client of the projects API at base.
func New(base string) *Client {
	return &Client{Base: strings.TrimRight(base, "/"), HTTP: &http.Client{Timeout: 15 * time.Second}}
}

var _ production.Projects = (*Client)(nil)

type createBody struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	SiteID      string   `json:"site_id"`
	CustomerID  string   `json:"customer_id,omitempty"`
	OrderID     string   `json:"order_id,omitempty"`
	Tags        []string `json:"tags"`
}

// Create creates a project and returns its ID.
func (c *Client) Create(ctx context.Context, in production.ProjectInput) (string, error) {
	var out struct {
		ID string `json:"id"`
	}
	body := createBody{Name: in.Name, Description: in.Description, SiteID: in.SiteID, CustomerID: in.CustomerID,
		OrderID: in.OrderID, Tags: []string{"vente"}}
	if err := c.call(ctx, http.MethodPost, "/v1/projects", body, &out); err != nil {
		return "", err
	}
	if out.ID == "" {
		return "", problem.BadGateway("projects answered without an ID")
	}
	return out.ID, nil
}

// Delete removes a project.
func (c *Client) Delete(ctx context.Context, id string) error {
	return c.call(ctx, http.MethodDelete, "/v1/projects/"+url.PathEscape(id), nil, nil)
}

// CreateNeed adds a need to a project and returns its ID.
func (c *Client) CreateNeed(ctx context.Context, projectID string, in production.NeedInput) (string, error) {
	var out struct {
		ID string `json:"id"`
	}
	body := map[string]any{"kind": in.Kind, "description": in.Description, "quantity": in.Quantity, "unit": in.Unit}
	if err := c.call(ctx, http.MethodPost, "/v1/projects/"+url.PathEscape(projectID)+"/needs", body, &out); err != nil {
		return "", err
	}
	if out.ID == "" {
		return "", problem.BadGateway("projects answered without an ID")
	}
	return out.ID, nil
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
		return problem.Unavailable("projects unavailable").Wrap(err)
	}
	defer func() { _ = res.Body.Close() }()
	if err := statusErr(res); err != nil {
		return err
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, maxJSON)).Decode(out); err != nil {
		return problem.BadGateway("projects answered an invalid body").Wrap(err)
	}
	return nil
}

// statusErr maps a projects answer to an error: missing projects permissions are forbidden, its
// rejections come back as project_rejected with their fields.
func statusErr(res *http.Response) error {
	s := res.StatusCode
	switch {
	case s >= 200 && s < 300:
		return nil
	case s == http.StatusNotFound:
		return problem.NotFound("project_not_found", "project not found")
	case s == http.StatusForbidden || s == http.StatusUnauthorized:
		return problem.Forbidden("projects permission required")
	case s == http.StatusTooManyRequests || s >= 500:
		return problem.Unavailable("projects unavailable").Wrap(fmt.Errorf("status %d", s))
	}
	var p problem.Problem
	_ = json.NewDecoder(io.LimitReader(res.Body, maxJSON)).Decode(&p)
	out := problem.Conflict("project_rejected", "projects refused the project")
	if p.Code != "" {
		out.Detail = p.Code
	}
	out.Fields = p.Fields
	return out
}
