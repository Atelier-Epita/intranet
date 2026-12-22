package clients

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
	EnvelopePending   = "pending"
	EnvelopeCompleted = "completed"
	EnvelopeRejected  = "rejected"
	EnvelopeCancelled = "cancelled"
)

// EnvelopeField is a signature field placed in percent of a page.
type EnvelopeField struct {
	Type   string  `json:"type"`
	Page   int     `json:"page"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// EnvelopeSigner is a signer of a new envelope.
type EnvelopeSigner struct {
	Name   string          `json:"name"`
	Email  string          `json:"email"`
	Fields []EnvelopeField `json:"fields"`
}

// NewEnvelope is a document to sign.
type NewEnvelope struct {
	Owner       string           `json:"owner"`
	Parents     []string         `json:"parents"`
	Kind        string           `json:"kind"`
	Title       string           `json:"title"`
	Language    string           `json:"language"`
	RedirectURL string           `json:"redirect_url,omitempty"`
	Document    []byte           `json:"document"`
	Signers     []EnvelopeSigner `json:"signers"`
}

// EnvelopeSignerState is the state of a signer; Token is a bearer secret.
type EnvelopeSignerState struct {
	Index      int        `json:"index"`
	Token      string     `json:"token"`
	SigningURL string     `json:"signing_url"`
	SignedAt   *time.Time `json:"signed_at"`
}

// Envelope is an envelope of the signatures service.
type Envelope struct {
	ID                string                `json:"id"`
	Owner             string                `json:"owner"`
	Status            string                `json:"status"`
	Signers           []EnvelopeSignerState `json:"signers"`
	SignedFileID      string                `json:"signed_file_id"`
	CertificateFileID string                `json:"certificate_file_id"`
	CompletedAt       *time.Time            `json:"completed_at"`
}

// Signatures calls the internal API of the signatures service as the borrowing service principal.
// It does not use svcclient, which hides the problem code of conflicts.
type Signatures struct {
	base string
	http *http.Client
	// token is nil without signer: electronic signature is then disabled.
	token svcclient.Token
}

// NewSignatures returns a client of the signatures service at baseURL; a nil signer disables it.
func NewSignatures(baseURL string, signer *principal.Signer) *Signatures {
	s := &Signatures{base: strings.TrimRight(baseURL, "/") + "/internal/v1/envelopes", http: &http.Client{Timeout: timeout}}
	if signer != nil {
		s.token = svcclient.Service(signer, "borrowing")
	}
	return s
}

// Create sends a document for signature.
func (s *Signatures) Create(ctx context.Context, in NewEnvelope) (Envelope, error) {
	return s.call(ctx, http.MethodPost, "", in)
}

// Get reads an envelope.
func (s *Signatures) Get(ctx context.Context, id string) (Envelope, error) {
	return s.call(ctx, http.MethodGet, "/"+url.PathEscape(id), nil)
}

// Sync refreshes an envelope from Documenso and returns it.
func (s *Signatures) Sync(ctx context.Context, id string) (Envelope, error) {
	return s.call(ctx, http.MethodPost, "/"+url.PathEscape(id)+"/sync", nil)
}

// Cancel withdraws a pending envelope.
func (s *Signatures) Cancel(ctx context.Context, id string) (Envelope, error) {
	return s.call(ctx, http.MethodPost, "/"+url.PathEscape(id)+"/cancel", nil)
}

func (s *Signatures) call(ctx context.Context, method, path string, in any) (Envelope, error) {
	var out Envelope
	if s.token == nil {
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
	req, err := http.NewRequestWithContext(ctx, method, s.base+path, body)
	if err != nil {
		return out, problem.Internal(err)
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	tok, err := s.token(ctx)
	if err != nil {
		return out, problem.Internal(err)
	}
	req.Header.Set(principal.Header, tok)
	res, err := s.http.Do(req)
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
