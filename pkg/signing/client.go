// Package signing calls the signatures service: an owner service sends a PDF for electronic
// signature, hands the signing sessions to the signers and applies the outcome.
package signing

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
)

// Envelope statuses of the signatures service.
const (
	StatusPending   = "pending"
	StatusCompleted = "completed"
	StatusRejected  = "rejected"
	StatusCancelled = "cancelled"
)

// Field types.
const (
	FieldSignature = "SIGNATURE"
	FieldDate      = "DATE"
	// FieldText is a text the signer must type; it needs a label.
	FieldText = "TEXT"
)

const timeout = 30 * time.Second

// Field is a signature field placed in percent of a page.
type Field struct {
	Type   string  `json:"type"`
	Page   int     `json:"page"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	// Label is what a text field asks for.
	Label string `json:"label,omitempty"`
	// FontSize is the size of the filled text in points (0: Documenso's default).
	FontSize int `json:"font_size,omitempty"`
}

// Signer is a signer of a new envelope.
type Signer struct {
	Name   string  `json:"name"`
	Email  string  `json:"email"`
	Fields []Field `json:"fields"`
}

// NewEnvelope is a document to sign.
type NewEnvelope struct {
	Owner       string   `json:"owner"`
	Parents     []string `json:"parents"`
	Kind        string   `json:"kind"`
	Title       string   `json:"title"`
	Language    string   `json:"language"`
	RedirectURL string   `json:"redirect_url,omitempty"`
	Document    []byte   `json:"document"`
	Signers     []Signer `json:"signers"`
}

// SignerState is the state of a signer; Token is a bearer secret.
type SignerState struct {
	Index      int        `json:"index"`
	Token      string     `json:"token"`
	SigningURL string     `json:"signing_url"`
	SignedAt   *time.Time `json:"signed_at"`
}

// Envelope is an envelope of the signatures service.
type Envelope struct {
	ID                string        `json:"id"`
	Owner             string        `json:"owner"`
	Status            string        `json:"status"`
	Signers           []SignerState `json:"signers"`
	SignedFileID      string        `json:"signed_file_id"`
	CertificateFileID string        `json:"certificate_file_id"`
	CompletedAt       *time.Time    `json:"completed_at"`
}

// Client calls the internal API of the signatures service as the owner service.
// It does not use svcclient, which hides the problem code of conflicts.
type Client struct {
	base string
	http *http.Client
	// token is nil without signer: electronic signature is then disabled.
	token svcclient.Token
}

// New returns a client of the signatures service at baseURL acting as service; a nil signer
// disables it.
func New(baseURL, service string, signer *principal.Signer) *Client {
	c := &Client{base: strings.TrimRight(baseURL, "/") + "/internal/v1/envelopes", http: &http.Client{Timeout: timeout}}
	if signer != nil {
		c.token = svcclient.Service(signer, service)
	}
	return c
}

// Create sends a document for signature.
func (c *Client) Create(ctx context.Context, in NewEnvelope) (Envelope, error) {
	return c.call(ctx, http.MethodPost, "", in)
}

// Get reads an envelope.
func (c *Client) Get(ctx context.Context, id string) (Envelope, error) {
	return c.call(ctx, http.MethodGet, "/"+url.PathEscape(id), nil)
}

// Sync refreshes an envelope from Documenso and returns it.
func (c *Client) Sync(ctx context.Context, id string) (Envelope, error) {
	return c.call(ctx, http.MethodPost, "/"+url.PathEscape(id)+"/sync", nil)
}

// Cancel withdraws a pending envelope.
func (c *Client) Cancel(ctx context.Context, id string) (Envelope, error) {
	return c.call(ctx, http.MethodPost, "/"+url.PathEscape(id)+"/cancel", nil)
}

func (c *Client) call(ctx context.Context, method, path string, in any) (Envelope, error) {
	var out Envelope
	if c.token == nil {
		return out, problem.Unavailable("electronic signature is not configured").WithCode("signature_unavailable")
	}
	var body io.Reader
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return out, problem.Internal(err)
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, body)
	if err != nil {
		return out, problem.Internal(err)
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	tok, err := c.token(ctx)
	if err != nil {
		return out, problem.Internal(err)
	}
	req.Header.Set(principal.Header, tok)
	res, err := c.http.Do(req)
	if err != nil {
		return out, signatureDown(err)
	}
	defer func() { _ = res.Body.Close() }()
	answer := json.NewDecoder(io.LimitReader(res.Body, 1<<20))
	switch {
	case res.StatusCode == http.StatusNotFound:
		return out, svcclient.ErrNotFound
	case res.StatusCode >= 500 || res.StatusCode == http.StatusTooManyRequests:
		return out, signatureDown(fmt.Errorf("status %d", res.StatusCode))
	case res.StatusCode < 200 || res.StatusCode >= 300:
		var p problem.Problem
		_ = answer.Decode(&p)
		if res.StatusCode == http.StatusConflict && p.Code != "" {
			return out, problem.Conflict(p.Code, "signature request: "+p.Detail)
		}
		return out, problem.BadGateway("signatures refused the request").Wrap(fmt.Errorf("status %d %s", res.StatusCode, p.Code))
	}
	if err := answer.Decode(&out); err != nil {
		return out, problem.BadGateway("signatures answered an invalid body").Wrap(err)
	}
	return out, nil
}

func signatureDown(err error) error {
	return problem.Unavailable("electronic signature unavailable").WithCode("signature_unavailable").Wrap(err)
}
