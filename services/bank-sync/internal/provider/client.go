package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

const (
	maxBody       = 16 << 20
	maxRetryAfter = 30 * time.Second
)

// StatusError is a non-2xx provider answer. It never carries the response body (it may hold
// personal or secret data).
type StatusError struct {
	Provider string
	Status   int
	// Header keeps the response headers (Wise SCA reads its challenge from them).
	Header http.Header
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("provider %s: status %d", e.Provider, e.Status)
}

// HTTPStatus returns the status of a StatusError in err's chain, 0 otherwise.
func HTTPStatus(err error) int {
	if se, ok := errors.AsType[*StatusError](err); ok {
		return se.Status
	}
	return 0
}

// Client is an HTTP client with timeouts and retries with exponential backoff on network errors,
// 429 and 5xx answers. It never logs requests (they carry credentials).
type Client struct {
	Name    string
	HTTP    *http.Client
	Retries int
	Backoff time.Duration
	// Sleep waits between attempts (tests replace it).
	Sleep func(ctx context.Context, d time.Duration) error
}

// NewClient returns a client with the given per-request timeout, 3 retries and a 500 ms base backoff.
func NewClient(name string, timeout time.Duration) *Client {
	return &Client{Name: name, HTTP: &http.Client{Timeout: timeout}, Retries: 3, Backoff: 500 * time.Millisecond, Sleep: sleep}
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// Request is one HTTP call.
type Request struct {
	Method string
	URL    string
	Header http.Header
	// Body is sent as JSON when not nil.
	Body any
}

// Do sends req and decodes a 2xx JSON answer into out (nil to discard).
func (c *Client) Do(ctx context.Context, req Request, out any) error {
	var body []byte
	if req.Body != nil {
		b, err := json.Marshal(req.Body)
		if err != nil {
			return fmt.Errorf("provider %s: encode: %w", c.Name, err)
		}
		body = b
	}
	for attempt := 0; ; attempt++ {
		raw, err := c.once(ctx, req, body)
		if err == nil {
			if out == nil || len(raw) == 0 {
				return nil
			}
			if err := json.Unmarshal(raw, out); err != nil {
				return fmt.Errorf("provider %s: decode answer: %w", c.Name, err)
			}
			return nil
		}
		wait, retry := c.retryable(err, attempt)
		if !retry {
			return err
		}
		if serr := c.Sleep(ctx, wait); serr != nil {
			return errors.Join(err, serr)
		}
	}
}

func (c *Client) retryable(err error, attempt int) (time.Duration, bool) {
	if attempt >= c.Retries {
		return 0, false
	}
	wait := c.Backoff << attempt
	se, ok := errors.AsType[*StatusError](err)
	if !ok {
		return wait, true // network error
	}
	if se.Status != http.StatusTooManyRequests && se.Status < 500 {
		return 0, false
	}
	if s, perr := strconv.Atoi(se.Header.Get("Retry-After")); perr == nil && s >= 0 {
		wait = min(time.Duration(s)*time.Second, maxRetryAfter)
	}
	return wait, true
}

func (c *Client) once(ctx context.Context, req Request, body []byte) ([]byte, error) {
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	hr, err := http.NewRequestWithContext(ctx, req.Method, req.URL, rd)
	if err != nil {
		return nil, fmt.Errorf("provider %s: request: %w", c.Name, err)
	}
	for k, vs := range req.Header {
		for _, v := range vs {
			hr.Header.Add(k, v)
		}
	}
	hr.Header.Set("Accept", "application/json")
	if body != nil {
		hr.Header.Set("Content-Type", "application/json")
	}
	res, err := c.HTTP.Do(hr)
	if err != nil {
		// The URL may hold identifiers but never credentials; drop the wrapped error details anyway.
		return nil, fmt.Errorf("provider %s: %s unreachable", c.Name, req.Method)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxBody))
	if err != nil {
		return nil, fmt.Errorf("provider %s: read answer: %w", c.Name, err)
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return nil, &StatusError{Provider: c.Name, Status: res.StatusCode, Header: res.Header}
	}
	return raw, nil
}
