// Package afnor is a client of the API of the French approved e-invoicing platforms, standardised by
// AFNOR XP Z12-013: the Flow and Directory services, version 1.3.0, with OAuth 2 client credentials.
package afnor

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	// maxAnswer bounds the JSON answers, maxFile the files read.
	maxAnswer = 4 << 20
	maxFile   = 20 << 20
	// renewBefore is how long before its end a token is renewed.
	renewBefore = time.Minute
)

// ErrNotFound is returned for a 404 answer.
var ErrNotFound = errors.New("afnor: not found")

// Error is an error answer of the platform. Its message is written by the platform for developers.
type Error struct {
	Status  int
	Code    string `json:"errorCode"`
	Message string `json:"errorMessage"`
}

func (e *Error) Error() string {
	return fmt.Sprintf("afnor: status %d %s %s", e.Status, e.Code, e.Message)
}

// Refused reports whether the platform refuses the request itself: sending it again is useless.
func Refused(err error) (*Error, bool) {
	var e *Error
	if !errors.As(err, &e) {
		return nil, false
	}
	switch e.Status {
	case http.StatusBadRequest, http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType, http.StatusUnprocessableEntity:
		return e, true
	}
	return nil, false
}

// Config locates the platform and its credentials.
type Config struct {
	FlowURL      string
	DirectoryURL string
	TokenURL     string
	ClientID     string
	ClientSecret string
}

// Enabled reports whether a platform is configured.
func (c Config) Enabled() bool { return c.ClientID != "" }

// Client calls the platform. It is safe for concurrent use.
type Client struct {
	HTTP *http.Client
	cfg  Config

	mu      sync.Mutex
	token   string
	expires time.Time
}

// New returns a client with a 30 s timeout.
func New(cfg Config) *Client {
	cfg.FlowURL, cfg.DirectoryURL = strings.TrimRight(cfg.FlowURL, "/"), strings.TrimRight(cfg.DirectoryURL, "/")
	return &Client{HTTP: &http.Client{Timeout: 30 * time.Second}, cfg: cfg}
}

func (c *Client) bearer(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token != "" && time.Now().Before(c.expires) {
		return c.token, nil
	}
	form := url.Values{"grant_type": {"client_credentials"}, "client_id": {c.cfg.ClientID}, "client_secret": {c.cfg.ClientSecret}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := c.send(req, &out); err != nil {
		return "", fmt.Errorf("afnor: token: %w", err)
	}
	if out.AccessToken == "" {
		return "", errors.New("afnor: token: empty answer")
	}
	c.token, c.expires = out.AccessToken, time.Now().Add(time.Duration(out.ExpiresIn)*time.Second-renewBefore)
	return c.token, nil
}

// do sends an authenticated request; a 401 answer forgets the token, for the next call.
func (c *Client) do(ctx context.Context, method, u, contentType string, body []byte, out any) error {
	token, err := c.bearer(ctx)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, method, u, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	err = c.send(req, out)
	var e *Error
	if errors.As(err, &e) && e.Status == http.StatusUnauthorized {
		c.mu.Lock()
		c.token = ""
		c.mu.Unlock()
	}
	return err
}

// send decodes a 2xx answer into out: JSON, or the raw body for *[]byte.
func (c *Client) send(req *http.Request, out any) error {
	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		e := &Error{Status: res.StatusCode}
		_ = json.NewDecoder(io.LimitReader(res.Body, maxAnswer)).Decode(e)
		if res.StatusCode == http.StatusNotFound {
			return errors.Join(ErrNotFound, e)
		}
		return e
	}
	raw, ok := out.(*[]byte)
	if !ok {
		return json.NewDecoder(io.LimitReader(res.Body, maxAnswer)).Decode(out)
	}
	if *raw, err = io.ReadAll(io.LimitReader(res.Body, maxFile+1)); err == nil && len(*raw) > maxFile {
		err = errors.New("afnor: file too large")
	}
	return err
}

// Submit sends a file and returns the ID of its flow. trackingID finds the flow again when the answer
// is lost.
func (c *Client) Submit(ctx context.Context, f File) (string, error) {
	sum := sha256.Sum256(f.Data)
	info, err := json.Marshal(map[string]string{"flowSyntax": f.Syntax, "name": f.Name, "processingRule": f.Rule,
		"flowProfile": f.Profile, "trackingId": f.TrackingID, "sha256": hex.EncodeToString(sum[:])})
	if err != nil {
		return "", err
	}
	// Writes to a bytes.Buffer cannot fail.
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, _ := w.CreatePart(textproto.MIMEHeader{"Content-Disposition": {`form-data; name="flowInfo"`}, "Content-Type": {"application/json"}})
	_, _ = part.Write(info)
	part, _ = w.CreatePart(textproto.MIMEHeader{"Content-Disposition": {multipart.FileContentDisposition("file", f.Name)}, "Content-Type": {f.ContentType}})
	_, _ = part.Write(f.Data)
	_ = w.Close()
	var out struct {
		FlowID string `json:"flowId"`
	}
	if err := c.do(ctx, http.MethodPost, c.cfg.FlowURL+"/v1/flows", w.FormDataContentType(), body.Bytes(), &out); err != nil {
		return "", err
	}
	if out.FlowID == "" {
		return "", errors.New("afnor: flow without ID")
	}
	return out.FlowID, nil
}

// Search returns a page of flows and the cursor of the next one, "" on the last.
func (c *Client) Search(ctx context.Context, where Where, cursor string) ([]Flow, string, error) {
	in := map[string]any{"where": where, "limit": 100}
	if cursor != "" {
		in["cursor"] = cursor
	}
	body, err := json.Marshal(in)
	if err != nil {
		return nil, "", err
	}
	var out struct {
		Results    []Flow `json:"results"`
		NextCursor string `json:"nextCursor"`
	}
	err = c.do(ctx, http.MethodPost, c.cfg.FlowURL+"/v1/flows/search", "application/json", body, &out)
	return out.Results, out.NextCursor, err
}

// Download reads a version of the file of a flow.
func (c *Client) Download(ctx context.Context, flowID, docType string) ([]byte, error) {
	var out []byte
	err := c.do(ctx, http.MethodGet, c.cfg.FlowURL+"/v1/flows/"+url.PathEscape(flowID)+"?docType="+url.QueryEscape(docType), "", nil, &out)
	return out, err
}

// Listed reports whether an address is in the directory of the reform.
func (c *Client) Listed(ctx context.Context, address string) (bool, error) {
	var out json.RawMessage
	err := c.do(ctx, http.MethodGet, c.cfg.DirectoryURL+"/v1/directory-line/code:"+url.PathEscape(address), "", nil, &out)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}
