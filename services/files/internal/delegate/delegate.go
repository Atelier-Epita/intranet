// Package delegate asks the service owning an attachment whether the caller may read or write it,
// when the permission derived from the owner ARN is not enough (e.g. a borrower on their own sheet).
package delegate

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Path is the internal endpoint every delegate serves.
const Path = "/internal/v1/attachments/authorize"

// Actions.
const (
	ActionRead  = "read"
	ActionWrite = "write"
	// ActionCreate adds a file without changing the others; only the projects delegate takes it.
	ActionCreate = "create"
)

// Request is the body sent to a delegate.
type Request struct {
	Owner   string   `json:"owner"`
	Parents []string `json:"parents"`
	Action  string   `json:"action"`
}

// Client calls the delegates configured per owner service.
type Client struct {
	// URLs maps an owner service to the base URL of its delegate.
	URLs map[string]string
	HTTP *http.Client
}

// New returns a client for the delegates with the given call timeout.
func New(urls map[string]string, timeout time.Duration) *Client {
	return &Client{URLs: urls, HTTP: &http.Client{Timeout: timeout}}
}

// Handles reports whether a delegate is configured for service.
func (c *Client) Handles(service string) bool { return c != nil && c.URLs[service] != "" }

// Authorize returns nil when the delegate of service allows the action, a 403 problem when it
// denies it (401/403/404) and a 503 problem when it cannot answer.
func (c *Client) Authorize(ctx context.Context, service, owner string, parents []string, action string) error {
	base := c.URLs[service]
	if base == "" {
		return problem.Forbidden("permission denied")
	}
	if parents == nil {
		parents = []string{}
	}
	body, err := json.Marshal(Request{Owner: owner, Parents: parents, Action: action})
	if err != nil {
		return problem.Internal(err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+Path, bytes.NewReader(body))
	if err != nil {
		return problem.Internal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(principal.Header, principal.TokenFromContext(ctx))
	if rid := principal.FromContext(ctx).RequestID; rid != "" {
		req.Header.Set("X-Request-Id", rid)
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return unavailable(err)
	}
	defer func() { _ = res.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 64<<10))
	switch res.StatusCode {
	case http.StatusNoContent:
		return nil
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound:
		return problem.Forbidden("permission denied")
	}
	return unavailable(fmt.Errorf("delegate %s answered %d", service, res.StatusCode))
}

func unavailable(err error) error {
	return problem.Unavailable("attachment authorization unavailable").Wrap(err)
}
