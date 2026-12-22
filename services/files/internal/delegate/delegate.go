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

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Path is the internal endpoint every delegate serves.
const Path = "/internal/v1/attachments/authorize"

// Actions.
const (
	ActionRead  = "read"
	ActionWrite = "write"
)

// Request is the body sent to a delegate.
type Request struct {
	Owner   string   `json:"owner"`
	Parents []string `json:"parents"`
	Action  string   `json:"action"`
}

// Client calls the delegates configured per owner service.
type Client struct {
	urls map[string]string
	http *http.Client
}

// New returns a client with the given call timeout; urls maps an owner service to the base URL of
// its delegate.
func New(urls map[string]string, timeout time.Duration) *Client {
	return &Client{urls: urls, http: &http.Client{Timeout: timeout}}
}

// Authorize returns nil when the delegate of service allows the action, a 403 problem when it
// denies it (401/403/404) or is not configured, and a 503 problem when it cannot answer. Only a 204
// allows the action: a misconfigured URL answering 200 must not grant access.
func (c *Client) Authorize(ctx context.Context, service, owner string, parents []string, write bool) error {
	base := c.urls[service]
	if base == "" {
		return problem.Forbidden("permission denied")
	}
	action := ActionRead
	if write {
		action = ActionWrite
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
		req.Header.Set(httpx.RequestIDHeader, rid)
	}
	res, err := c.http.Do(req)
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
