// Package agent is the reference device agent: it sends heartbeats, long-polls its jobs through the
// gateway with the device API key and hands them to a driver.
package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Job is a job received from the devices service.
type Job struct {
	ID      string         `json:"id"`
	Type    string         `json:"type"`
	Payload map[string]any `json:"payload"`
}

// Client calls the agent API.
type Client struct {
	// BaseURL is the gateway URL (e.g. https://api.atelier-maker.fr).
	BaseURL string
	Key     string
	HTTP    *http.Client
}

// NewClient returns a client whose timeout covers the long poll.
func NewClient(base, key string) *Client {
	return &Client{BaseURL: strings.TrimRight(base, "/"), Key: key, HTTP: &http.Client{Timeout: 45 * time.Second}}
}

// StatusError is a non-2xx answer.
type StatusError struct{ Status int }

func (e *StatusError) Error() string { return fmt.Sprintf("agent: status %d", e.Status) }

func (c *Client) do(ctx context.Context, method, path string, in, out any) ([]byte, error) {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(b)
	}
	url := path
	if strings.HasPrefix(path, "/") {
		url = c.BaseURL + path
	}
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return nil, &StatusError{Status: res.StatusCode}
	}
	if out != nil {
		return raw, json.Unmarshal(raw, out)
	}
	return raw, nil
}

// Heartbeat reports the device status with metadata.
func (c *Client) Heartbeat(ctx context.Context, status string, meta map[string]string) error {
	_, err := c.do(ctx, http.MethodPost, "/v1/devices/agent/heartbeat", map[string]any{"status": status, "metadata": meta}, nil)
	return err
}

// Jobs long-polls the pending jobs.
func (c *Client) Jobs(ctx context.Context, wait time.Duration) ([]Job, error) {
	var page struct {
		Items []Job `json:"items"`
	}
	_, err := c.do(ctx, http.MethodGet, fmt.Sprintf("/v1/devices/agent/jobs?wait=%d", int(wait/time.Second)), nil, &page)
	return page.Items, err
}

// Ack marks a job started.
func (c *Client) Ack(ctx context.Context, id string) error {
	_, err := c.do(ctx, http.MethodPost, "/v1/devices/agent/jobs/"+id+"/ack", nil, nil)
	return err
}

// Done completes a job.
func (c *Client) Done(ctx context.Context, id string, result map[string]any) error {
	_, err := c.do(ctx, http.MethodPost, "/v1/devices/agent/jobs/"+id+"/done", map[string]any{"result": result}, nil)
	return err
}

// Fail fails a job with a short message (no personal data).
func (c *Client) Fail(ctx context.Context, id, msg string) error {
	_, err := c.do(ctx, http.MethodPost, "/v1/devices/agent/jobs/"+id+"/fail", map[string]any{"error": msg}, nil)
	return err
}

// Get downloads a resource of the API (label SVG).
func (c *Client) Get(ctx context.Context, path string) ([]byte, error) {
	return c.do(ctx, http.MethodGet, path, nil, nil)
}
