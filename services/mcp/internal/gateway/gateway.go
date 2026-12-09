// Package gateway calls the intranet REST API through the gateway with the caller's own credentials,
// so authentication, authorization, audit and rate limits apply exactly as for any API client.
package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// maxBody bounds the upstream answer read into memory.
const maxBody = 4 << 20

// Caller identifies the MCP client on whose behalf a request is made.
type Caller struct {
	// Token is the raw bearer credential (OAuth access token, API key or dev session).
	Token        string
	ForwardedFor string
	RequestID    string
}

// Request is one REST call.
type Request struct {
	Method string
	Path   string
	Query  url.Values
	// Body is sent as JSON when not nil.
	Body  json.RawMessage
	Admin bool
}

// Response is the raw upstream answer.
type Response struct {
	Status      int
	ContentType string
	Body        []byte
}

// OK reports a 2xx status.
func (r Response) OK() bool { return r.Status >= 200 && r.Status < 300 }

// Client is a gateway REST client.
type Client struct {
	base string
	hc   *http.Client
}

// New returns a client for the gateway base URL.
func New(baseURL string, timeout time.Duration) *Client {
	return &Client{base: baseURL, hc: &http.Client{Timeout: timeout, Transport: otelhttp.NewTransport(http.DefaultTransport)}}
}

// Do sends r as c; only transport failures are returned as errors.
func (cl *Client) Do(ctx context.Context, c Caller, r Request) (Response, error) {
	u := cl.base + r.Path
	if len(r.Query) > 0 {
		u += "?" + r.Query.Encode()
	}
	var body io.Reader
	if r.Body != nil {
		body = bytes.NewReader(r.Body)
	}
	req, err := http.NewRequestWithContext(ctx, r.Method, u, body)
	if err != nil {
		return Response{}, fmt.Errorf("gateway: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Accept", "application/json")
	if r.Body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.ForwardedFor != "" {
		req.Header.Set("X-Forwarded-For", c.ForwardedFor)
	}
	if c.RequestID != "" {
		req.Header.Set("X-Request-Id", c.RequestID)
	}
	if r.Admin {
		req.Header.Set("X-Atl-Admin-Mode", "1")
	}
	res, err := cl.hc.Do(req)
	if err != nil {
		return Response{}, fmt.Errorf("gateway: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	b, err := io.ReadAll(io.LimitReader(res.Body, maxBody))
	if err != nil {
		return Response{}, fmt.Errorf("gateway: read: %w", err)
	}
	return Response{Status: res.StatusCode, ContentType: res.Header.Get("Content-Type"), Body: b}, nil
}
