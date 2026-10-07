// Package clients calls the internal services borrowing depends on: inventory, files and vision.
package clients

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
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

// forward copies the caller principal token and request ID onto req.
func forward(ctx context.Context, req *http.Request) {
	if tok := principal.TokenFromContext(ctx); tok != "" {
		req.Header.Set(principal.Header, tok)
	}
	if rid := principal.FromContext(ctx).RequestID; rid != "" {
		req.Header.Set("X-Request-Id", rid)
	}
}

// doJSON sends req and decodes a 2xx JSON answer into out.
func doJSON(hc *http.Client, req *http.Request, name string, out any) error {
	res, err := hc.Do(req)
	if err != nil {
		return problem.Unavailable(name + " unavailable").Wrap(err)
	}
	defer func() { _ = res.Body.Close() }()
	if err := statusErr(res, name); err != nil {
		return err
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
	case s == http.StatusRequestEntityTooLarge:
		return problem.PayloadTooLarge("image is too large")
	case s == http.StatusUnsupportedMediaType:
		return problem.UnsupportedMediaType("unsupported image format")
	case s == http.StatusBadRequest || s == http.StatusUnprocessableEntity:
		return problem.Validation(map[string]string{"image": "invalid"})
	case s == http.StatusTooManyRequests || s >= 500:
		return problem.Unavailable(name + " unavailable").Wrap(fmt.Errorf("status %d", s))
	default:
		return problem.BadGateway(name + " answered an unexpected status").Wrap(fmt.Errorf("status %d", s))
	}
}
