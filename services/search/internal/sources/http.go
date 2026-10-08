// Package sources reads the indexed resources from their owning services with the search service
// principal and turns them into search documents (no private PII).
package sources

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/search/internal/model"
)

// ErrNotFound is returned for 404 and 410 answers.
var ErrNotFound = errors.New("sources: not found")

const maxJSON = 8 << 20

// Signer issues principal tokens.
type Signer interface {
	Sign(p principal.Principal) (string, error)
}

// Client calls the upstream services with the search service principal.
type Client struct {
	HTTP   *http.Client
	Signer Signer
}

// ServiceContext returns ctx carrying the service principal and its signed token.
func ServiceContext(ctx context.Context, s Signer) (context.Context, error) {
	p := principal.Principal{ID: model.Service, Kind: principal.KindService, RequestID: principal.FromContext(ctx).RequestID}
	tok, err := s.Sign(p)
	if err != nil {
		return ctx, problem.Internal(err)
	}
	return principal.WithToken(principal.WithContext(ctx, p), tok), nil
}

// get sends a GET request with the service token and decodes a 2xx answer into out.
func (c *Client) get(ctx context.Context, rawURL string, out any) error {
	ctx, err := ServiceContext(ctx, c.Signer)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return problem.Internal(err)
	}
	req.Header.Set(principal.Header, principal.TokenFromContext(ctx))
	res, err := c.HTTP.Do(req)
	if err != nil {
		return problem.Unavailable("upstream service unavailable").Wrap(err)
	}
	defer func() { _ = res.Body.Close() }()
	switch s := res.StatusCode; {
	case s == http.StatusNotFound || s == http.StatusGone:
		return ErrNotFound
	case s < 200 || s >= 300:
		return problem.Unavailable("upstream service answered an unexpected status").Wrap(fmt.Errorf("GET %s: status %d", req.URL.Path, s))
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, maxJSON)).Decode(out); err != nil {
		return problem.BadGateway("upstream service answered an invalid body").Wrap(err)
	}
	return nil
}

// page is a list endpoint answer.
type page[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor"`
}

// Source reads one resource type.
type Source struct {
	Type string
	// one is the URL of a resource, list the URL of a list page (cursor appended).
	one  func(id string) string
	list string
	// convert maps the raw JSON of a resource to a document; ok false means "not indexed".
	convert func(raw json.RawMessage) (model.Document, bool)
	// unwrap extracts the resource from a by-ID answer (directory pages); nil for plain objects.
	unwrap func(raw json.RawMessage) (json.RawMessage, error)
}

// Fetch returns the current document of id; found is false when the resource is gone or must
// not be indexed.
func (c *Client) Fetch(ctx context.Context, s Source, id string) (model.Document, bool, error) {
	var raw json.RawMessage
	err := c.get(ctx, s.one(id), &raw)
	if errors.Is(err, ErrNotFound) {
		return model.Document{}, false, nil
	}
	if err != nil {
		return model.Document{}, false, err
	}
	if s.unwrap != nil {
		if raw, err = s.unwrap(raw); err != nil || raw == nil {
			return model.Document{}, false, err
		}
	}
	d, ok := s.convert(raw)
	return d, ok && d.ID == id, nil
}

// List returns a page of documents and the next cursor ("" at the end).
func (c *Client) List(ctx context.Context, s Source, cursor string) ([]model.Document, string, error) {
	sep := "?"
	if strings.Contains(s.list, "?") {
		sep = "&"
	}
	var p page[json.RawMessage]
	if err := c.get(ctx, s.list+sep+"cursor="+url.QueryEscape(cursor), &p); err != nil {
		return nil, "", err
	}
	var out []model.Document
	for _, raw := range p.Items {
		if d, ok := s.convert(raw); ok {
			out = append(out, d)
		}
	}
	return out, p.NextCursor, nil
}

func join(base, path string) string { return strings.TrimRight(base, "/") + path }

// decode unmarshals raw into a T; ok is false on malformed JSON.
func decode[T any](raw json.RawMessage) (T, bool) {
	var v T
	return v, json.Unmarshal(raw, &v) == nil
}
