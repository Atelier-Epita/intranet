// Package svcclient calls the JSON API of other services.
package svcclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Errors returned for the statuses callers usually handle.
var (
	ErrNotFound = errors.New("svcclient: not found")
	// ErrForbidden is a 401 or 403 answer.
	ErrForbidden = errors.New("svcclient: forbidden")
)

// maxBody bounds the answers read.
const maxBody = 1 << 20

// StatusError is the cause of the problems returned for other error statuses.
type StatusError int

func (s StatusError) Error() string { return fmt.Sprintf("status %d", int(s)) }

// Token returns the principal token of a call; "" sends none.
type Token func(ctx context.Context) (string, error)

// Caller forwards the token of the principal in ctx.
func Caller(ctx context.Context) (string, error) { return principal.TokenFromContext(ctx), nil }

// Service signs the token of the given service principal, keeping the request ID.
func Service(s principal.TokenSigner, service string) Token {
	return func(ctx context.Context) (string, error) {
		return s.Sign(principal.FromContext(principal.ServiceContext(ctx, service)))
	}
}

// Client calls one service.
type Client struct {
	HTTP *http.Client
	// MaxBody bounds the answers read, in bytes.
	MaxBody int64
	name    string
	base    string
	token   Token
}

// New returns a client with a 10 s timeout for the service at baseURL; name appears in problems.
func New(name, baseURL string, token Token) *Client {
	return &Client{HTTP: &http.Client{Timeout: 10 * time.Second}, MaxBody: maxBody,
		name: name, base: strings.TrimRight(baseURL, "/"), token: token}
}

// Call sends in as JSON (nil for no body) and decodes a 2xx answer into out: nil discards it and
// *[]byte receives it raw. Outages give 503 problems, other unexpected answers 502 ones.
func (c *Client) Call(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return problem.Internal(err)
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, body)
	if err != nil {
		return problem.Internal(err)
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return c.Do(req, out)
}

// Do sends a request built by the caller (e.g. an upload), adding the identity headers; see Call.
func (c *Client) Do(req *http.Request, out any) error {
	ctx := req.Context()
	tok, err := c.token(ctx)
	if err != nil {
		return problem.Internal(err)
	}
	if tok != "" {
		req.Header.Set(principal.Header, tok)
	}
	if rid := principal.FromContext(ctx).RequestID; rid != "" {
		req.Header.Set(httpx.RequestIDHeader, rid)
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return problem.Unavailable(c.name + " unavailable").Wrap(err)
	}
	defer func() { _ = res.Body.Close() }()
	if err := c.statusErr(res.StatusCode); err != nil || out == nil {
		return err
	}
	answer := io.LimitReader(res.Body, c.MaxBody)
	if raw, ok := out.(*[]byte); ok {
		if *raw, err = io.ReadAll(answer); err != nil {
			return problem.BadGateway(c.name + " answer unreadable").Wrap(err)
		}
		return nil
	}
	if err := json.NewDecoder(answer).Decode(out); err != nil {
		return problem.BadGateway(c.name + " answered an invalid body").Wrap(err)
	}
	return nil
}

func (c *Client) statusErr(s int) error {
	switch {
	case s >= 200 && s < 300:
		return nil
	case s == http.StatusNotFound:
		return ErrNotFound
	case s == http.StatusForbidden || s == http.StatusUnauthorized:
		return ErrForbidden
	case s == http.StatusTooManyRequests || s >= 500:
		return problem.Unavailable(c.name + " unavailable").Wrap(StatusError(s))
	}
	return problem.BadGateway(c.name + " answered an unexpected status").Wrap(StatusError(s))
}

// Status returns the unexpected status behind err, 0 when there is none.
func Status(err error) int {
	var s StatusError
	errors.As(err, &s)
	return int(s)
}
