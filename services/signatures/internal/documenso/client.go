// Package documenso is a minimal client of the Documenso v2 API: envelopes created from our own
// PDF, distributed without e-mail (signing tokens returned), read, downloaded and removed.
package documenso

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Envelope statuses.
const (
	StatusPending   = "PENDING"
	StatusCompleted = "COMPLETED"
	StatusRejected  = "REJECTED"
	StatusCancelled = "CANCELLED"
)

// Recipient signing statuses.
const (
	SigningSigned   = "SIGNED"
	SigningRejected = "REJECTED"
)

// ErrNotFound reports a missing envelope.
var ErrNotFound = errors.New("documenso: not found")

const (
	maxJSON = 4 << 20
	maxPDF  = 64 << 20
)

// Field is a field to fill, positioned in percent of the page (0–100).
type Field struct {
	Type   string  `json:"type"`
	Page   int     `json:"page"`
	X      float64 `json:"positionX"`
	Y      float64 `json:"positionY"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Meta   *Meta   `json:"fieldMeta,omitempty"`
}

// Meta holds the options of a field; Type is the field type in lower case.
type Meta struct {
	Type     string `json:"type"`
	Label    string `json:"label,omitempty"`
	Required bool   `json:"required,omitempty"`
	FontSize int    `json:"fontSize,omitempty"`
}

// MetaOf returns the options of a field, nil when it needs none. Text fields are required.
func MetaOf(typ, label string, fontSize int) *Meta {
	if typ == "SIGNATURE" || label == "" && fontSize == 0 {
		return nil
	}
	return &Meta{Type: strings.ToLower(typ), Label: label, Required: typ == "TEXT", FontSize: fontSize}
}

// NewRecipient is a signer of a new envelope.
type NewRecipient struct {
	Name   string  `json:"name"`
	Email  string  `json:"email"`
	Role   string  `json:"role"`
	Order  int     `json:"signingOrder,omitempty"`
	Fields []Field `json:"fields"`
}

// NewEnvelope describes an envelope to create.
type NewEnvelope struct {
	Title       string
	ExternalID  string
	Language    string
	RedirectURL string
	Recipients  []NewRecipient
	FileName    string
	PDF         []byte
}

// Recipient is a recipient as returned by the API.
type Recipient struct {
	ID            int        `json:"id"`
	Token         string     `json:"token"`
	SigningURL    string     `json:"signingUrl"`
	SigningOrder  *int       `json:"signingOrder"`
	SigningStatus string     `json:"signingStatus"`
	SignedAt      *time.Time `json:"signedAt"`
}

// Item is a document of an envelope.
type Item struct {
	ID string `json:"id"`
}

// Envelope is the state of an envelope.
type Envelope struct {
	ID         string      `json:"id"`
	ExternalID string      `json:"externalId"`
	Status     string      `json:"status"`
	Recipients []Recipient `json:"recipients"`
	Items      []Item      `json:"envelopeItems"`
}

// Client calls the Documenso API with a team token.
type Client struct {
	url   string
	token string
	http  *http.Client
}

// New returns a client of the Documenso instance at baseURL.
func New(baseURL, token string) *Client {
	return &Client{url: strings.TrimRight(baseURL, "/") + "/api/v2", token: token, http: &http.Client{Timeout: time.Minute}}
}

// Create uploads the PDF with its recipients and fields; it returns the envelope ID.
func (c *Client) Create(ctx context.Context, in NewEnvelope) (string, error) {
	meta := map[string]any{
		"distributionMethod": "NONE", "language": in.Language, "timezone": "Europe/Paris", "dateFormat": "dd/MM/yyyy",
		"drawSignatureEnabled": true, "typedSignatureEnabled": true, "uploadSignatureEnabled": false,
	}
	if in.RedirectURL != "" {
		meta["redirectUrl"] = in.RedirectURL
	}
	raw, err := json.Marshal(map[string]any{
		"title": in.Title, "type": "DOCUMENT", "externalId": in.ExternalID, "recipients": in.Recipients, "meta": meta,
	})
	if err != nil {
		return "", problem.Internal(err)
	}
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	err = w.WriteField("payload", string(raw))
	// CreateFormFile would send application/octet-stream, which Documenso rejects.
	h := textproto.MIMEHeader{}
	h.Set("Content-Disposition", multipart.FileContentDisposition("files", in.FileName))
	h.Set("Content-Type", "application/pdf")
	var part io.Writer
	if err == nil {
		part, err = w.CreatePart(h)
	}
	if err == nil {
		_, err = part.Write(in.PDF)
	}
	if err = errors.Join(err, w.Close()); err != nil {
		return "", problem.Internal(err)
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := c.do(ctx, http.MethodPost, "/envelope/create", w.FormDataContentType(), &body, &out); err != nil {
		return "", err
	}
	if out.ID == "" {
		return "", problem.BadGateway("documenso answered without an envelope ID")
	}
	return out.ID, nil
}

// Distribute sends the envelope without e-mail and returns the recipients with their tokens.
func (c *Client) Distribute(ctx context.Context, id string) ([]Recipient, error) {
	in := map[string]any{"envelopeId": id, "meta": map[string]any{"distributionMethod": "NONE"}}
	var out struct {
		Recipients []Recipient `json:"recipients"`
	}
	return out.Recipients, c.postJSON(ctx, "/envelope/distribute", in, &out)
}

// Get reads an envelope.
func (c *Client) Get(ctx context.Context, id string) (Envelope, error) {
	var out Envelope
	return out, c.do(ctx, http.MethodGet, "/envelope/"+url.PathEscape(id), "", nil, &out)
}

// DownloadSigned returns the signed PDF (signatures and audit trail) of an item.
func (c *Client) DownloadSigned(ctx context.Context, itemID string) ([]byte, error) {
	return c.download(ctx, "/envelope/item/"+url.PathEscape(itemID)+"/download?version=signed")
}

// DownloadCertificate returns the signing certificate PDF of an envelope.
func (c *Client) DownloadCertificate(ctx context.Context, id string) ([]byte, error) {
	return c.download(ctx, "/envelope/"+url.PathEscape(id)+"/certificate/download")
}

// Cancel cancels a pending envelope.
func (c *Client) Cancel(ctx context.Context, id string) error {
	return c.postJSON(ctx, "/envelope/cancel", map[string]any{"envelopeId": id}, nil)
}

// Delete removes an envelope; a missing one is not an error.
func (c *Client) Delete(ctx context.Context, id string) error {
	err := c.postJSON(ctx, "/envelope/delete", map[string]any{"envelopeId": id}, nil)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	return err
}

func (c *Client) postJSON(ctx context.Context, path string, in, out any) error {
	raw, err := json.Marshal(in)
	if err != nil {
		return problem.Internal(err)
	}
	return c.do(ctx, http.MethodPost, path, "application/json", bytes.NewReader(raw), out)
}

func (c *Client) request(ctx context.Context, method, path, contentType string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.url+path, body)
	if err != nil {
		return nil, problem.Internal(err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, problem.Unavailable("documenso unavailable").Wrap(err)
	}
	if res.StatusCode >= 200 && res.StatusCode < 300 {
		return res, nil
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, maxJSON))
	_ = res.Body.Close()
	switch {
	case res.StatusCode == http.StatusNotFound:
		return nil, ErrNotFound
	case res.StatusCode >= 500 || res.StatusCode == http.StatusTooManyRequests:
		return nil, problem.Unavailable("documenso unavailable").Wrap(fmt.Errorf("status %d", res.StatusCode))
	}
	return nil, problem.BadGateway("documenso refused the request").Wrap(fmt.Errorf("%s %s: status %d", method, path, res.StatusCode))
}

func (c *Client) do(ctx context.Context, method, path, contentType string, body io.Reader, out any) error {
	res, err := c.request(ctx, method, path, contentType, body)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if out == nil {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, maxJSON))
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, maxJSON)).Decode(out); err != nil {
		return problem.BadGateway("documenso answered an invalid body").Wrap(err)
	}
	return nil
}

func (c *Client) download(ctx context.Context, path string) ([]byte, error) {
	res, err := c.request(ctx, http.MethodGet, path, "", nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(res.Body, maxPDF+1))
	switch {
	case err != nil:
		return nil, problem.Unavailable("documenso download interrupted").Wrap(err)
	case len(data) > maxPDF:
		return nil, problem.BadGateway("documenso document too large")
	case !bytes.HasPrefix(data, []byte("%PDF-")):
		return nil, problem.BadGateway("documenso answered a non-PDF document")
	}
	return data, nil
}
