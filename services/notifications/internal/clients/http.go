// Package clients calls the services notifications depends on with its service identity:
// members (contacts, directory, expiring trainings) and authz (permission holders).
package clients

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// ServiceID is the subject of the notifications service principal.
const ServiceID = "notifications"

// ErrNotFound is returned for 404 answers.
var ErrNotFound = errors.New("clients: not found")

const maxJSON = 1 << 20

// Signer issues principal tokens.
type Signer interface {
	Sign(p principal.Principal) (string, error)
}

// ServiceContext returns ctx carrying the service principal and its signed token.
func ServiceContext(ctx context.Context, s Signer) (context.Context, error) {
	p := principal.Principal{ID: ServiceID, Kind: principal.KindService, RequestID: principal.FromContext(ctx).RequestID}
	tok, err := s.Sign(p)
	if err != nil {
		return ctx, problem.Internal(err)
	}
	return principal.WithToken(principal.WithContext(ctx, p), tok), nil
}

// getJSON sends a GET request with the service token and decodes a 2xx answer into out.
func getJSON(ctx context.Context, hc *http.Client, s Signer, name, url string, out any) error {
	ctx, err := ServiceContext(ctx, s)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return problem.Internal(err)
	}
	req.Header.Set(principal.Header, principal.TokenFromContext(ctx))
	res, err := hc.Do(req)
	if err != nil {
		return problem.Unavailable(name + " unavailable").Wrap(err)
	}
	defer func() { _ = res.Body.Close() }()
	switch s := res.StatusCode; {
	case s == http.StatusNotFound:
		return ErrNotFound
	case s >= 500 || s == http.StatusTooManyRequests:
		return problem.Unavailable(name + " unavailable").Wrap(fmt.Errorf("status %d", s))
	case s < 200 || s >= 300:
		return problem.BadGateway(name + " answered an unexpected status").Wrap(fmt.Errorf("status %d", s))
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, maxJSON)).Decode(out); err != nil {
		return problem.BadGateway(name + " answered an invalid body").Wrap(err)
	}
	return nil
}

func join(base, path string) string { return strings.TrimRight(base, "/") + path }
