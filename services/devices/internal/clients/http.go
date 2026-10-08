// Package clients calls the services devices depends on: authz (device API keys, with the service
// identity) and inventory (items, stock movements and label rendering).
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
	// ErrRejected is a 409 or 422 answer (e.g. insufficient stock, not a consumable).
	ErrRejected = errors.New("clients: rejected")
)

const maxBody = 1 << 20

// Signer issues principal tokens.
type Signer interface {
	Sign(p principal.Principal) (string, error)
}

// NewHTTP returns an HTTP client with a timeout suited to internal calls.
func NewHTTP(timeout time.Duration) *http.Client { return &http.Client{Timeout: timeout} }

// ServiceToken signs a devices service principal token carrying the request ID of ctx.
func ServiceToken(s Signer, ctx context.Context) (string, error) {
	return s.Sign(principal.Principal{ID: "devices", Kind: principal.KindService, RequestID: principal.FromContext(ctx).RequestID})
}

// call sends a JSON request with the given principal token and returns the raw 2xx body.
func call(ctx context.Context, hc *http.Client, name, method, url, token string, in any) ([]byte, error) {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return nil, problem.Internal(err)
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, problem.Internal(err)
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
		return nil, problem.Unavailable(name + " unavailable").Wrap(err)
	}
	defer func() { _ = res.Body.Close() }()
	if err := statusErr(res, name); err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxBody))
	if err != nil {
		return nil, problem.BadGateway(name + " answer unreadable").Wrap(err)
	}
	return raw, nil
}

// callJSON is call decoding the answer into out (nil to discard).
func callJSON(ctx context.Context, hc *http.Client, name, method, url, token string, in, out any) error {
	raw, err := call(ctx, hc, name, method, url, token, in)
	if err != nil || out == nil || len(raw) == 0 {
		return err
	}
	if err := json.Unmarshal(raw, out); err != nil {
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
	case s == http.StatusConflict || s == http.StatusUnprocessableEntity:
		return fmt.Errorf("%w: status %d", ErrRejected, s)
	case s == http.StatusTooManyRequests || s >= 500:
		return problem.Unavailable(name + " unavailable").Wrap(fmt.Errorf("status %d", s))
	default:
		return problem.BadGateway(name + " answered an unexpected status").Wrap(fmt.Errorf("status %d", s))
	}
}

func join(base, path string) string { return strings.TrimRight(base, "/") + path }
