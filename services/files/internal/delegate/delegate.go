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
	ActionRead   = "read"
	ActionWrite  = "write"
	ActionDelete = "delete"
)

// Request is the body sent to a delegate.
type Request struct {
	Owner   string   `json:"owner"`
	Parents []string `json:"parents"`
	Action  string   `json:"action"`
	// File is the file to read or delete, or the purpose of the file to upload; nil to list.
	File *File `json:"file,omitempty"`
}

// File describes a file to its owner service.
type File struct {
	ID         string `json:"id"`
	Purpose    string `json:"purpose"`
	UploadedBy string `json:"uploaded_by"`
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

// Authorize asks to do action on f, nil to read every file of the owner. It returns nil when the delegate of service allows the action, a 403 problem when it
// denies it (401/403/404) or is not configured, and a 503 problem when it cannot answer. Only a 204
// allows the action: a misconfigured URL answering 200 must not grant access.
func (c *Client) Authorize(ctx context.Context, service, owner string, parents []string, action string, f *File) error {
	return c.ask(ctx, service, Request{Owner: owner, Parents: parents, Action: action, File: f})
}

// AuthorizeDelete is Authorize for the deletion of f. Only call it for services that know ActionDelete.
func (c *Client) AuthorizeDelete(ctx context.Context, service, owner string, parents []string, f File) error {
	return c.ask(ctx, service, Request{Owner: owner, Parents: parents, Action: ActionDelete, File: &f})
}

func (c *Client) ask(ctx context.Context, service string, in Request) error {
	base := c.urls[service]
	if base == "" {
		return problem.Forbidden("permission denied")
	}
	body, err := json.Marshal(in)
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
