// Package clients calls the services projects depends on: authz (project roles, with the
// service identity) and inventory (project costs, with the caller principal).
package clients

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

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Errors mapped from upstream statuses.
var (
	ErrNotFound  = errors.New("clients: not found")
	ErrForbidden = errors.New("clients: forbidden")
)

const maxJSON = 1 << 20

// NewHTTP returns an HTTP client with a timeout suited to internal calls.
func NewHTTP(timeout time.Duration) *http.Client { return &http.Client{Timeout: timeout} }

// call sends a JSON request to base+path with the given principal token and decodes a 2xx answer
// into out (nil to discard).
func call(ctx context.Context, hc *http.Client, name, method, url, token string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return problem.Internal(err)
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return problem.Internal(err)
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set(principal.Header, token)
	}
	if rid := principal.FromContext(ctx).RequestID; rid != "" {
		req.Header.Set("X-Request-Id", rid)
	}
	res, err := hc.Do(req)
	if err != nil {
		return problem.Unavailable(name + " unavailable").Wrap(err)
	}
	defer func() { _ = res.Body.Close() }()
	if err := statusErr(res, name); err != nil {
		return err
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, maxJSON)).Decode(out); err != nil {
		return problem.BadGateway(name + " answered an invalid body").Wrap(err)
	}
	return nil
}

// statusErr maps an upstream status to an error; nil for 2xx.
func statusErr(res *http.Response, name string) error {
	switch s := res.StatusCode; {
	case s >= 200 && s < 300:
		return nil
	case s == http.StatusNotFound:
		return ErrNotFound
	case s == http.StatusForbidden || s == http.StatusUnauthorized:
		return ErrForbidden
	case s == http.StatusTooManyRequests || s >= 500:
		return problem.Unavailable(name + " unavailable").Wrap(fmt.Errorf("status %d", s))
	default:
		return problem.BadGateway(name + " answered an unexpected status").Wrap(fmt.Errorf("status %d", s))
	}
}

func join(base, path string) string { return strings.TrimRight(base, "/") + path }
