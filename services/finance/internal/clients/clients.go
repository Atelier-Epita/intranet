// Package clients calls the services finance depends on: authz (authenticated organisation settings,
// the seller identity) and files (invoice PDF archiving, with the service identity).
package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// ServiceID is the principal ID of the finance service.
const ServiceID = "finance"

const maxJSON = 1 << 20

// NewHTTP returns an HTTP client with a timeout suited to internal calls.
func NewHTTP(timeout time.Duration) *http.Client { return &http.Client{Timeout: timeout} }

// Organization is the seller identity from the authz organisation settings.
type Organization struct {
	AssociationName string `json:"association_name"`
	LegalName       string `json:"legal_name"`
	SIRET           string `json:"siret"`
	Address         string `json:"address"`
	ContactEmail    string `json:"contact_email"`
}

// Authz reads the full organisation settings with the service identity.
type Authz struct {
	BaseURL string
	HTTP    *http.Client
	Signer  *principal.Signer
}

// Organization returns the organisation settings.
func (a *Authz) Organization(ctx context.Context) (Organization, error) {
	var out Organization
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(a.BaseURL, "/")+"/v1/authz/settings/organization", nil)
	if err != nil {
		return out, problem.Internal(err)
	}
	tok, err := a.Signer.Sign(principal.Principal{ID: ServiceID, Kind: principal.KindService,
		RequestID: principal.FromContext(ctx).RequestID})
	if err != nil {
		return out, problem.Internal(err)
	}
	req.Header.Set(principal.Header, tok)
	return out, do(a.HTTP, req, "authz", &out)
}

// Files archives documents through the files service with the service identity.
type Files struct {
	BaseURL string
	HTTP    *http.Client
	Signer  *principal.Signer
}

// Upload stores data attached to owner and returns the file ID.
func (f *Files) Upload(ctx context.Context, owner string, parents []string, name, purpose string, data []byte) (string, error) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	fields := [][2]string{{"owner", owner}, {"purpose", purpose}}
	for _, p := range parents {
		fields = append(fields, [2]string{"parents", p})
	}
	for _, kv := range fields {
		if err := w.WriteField(kv[0], kv[1]); err != nil {
			return "", problem.Internal(err)
		}
	}
	part, err := w.CreateFormFile("file", name)
	if err == nil {
		_, err = part.Write(data)
	}
	if err == nil {
		err = w.Close()
	}
	if err != nil {
		return "", problem.Internal(err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(f.BaseURL, "/")+"/v1/files", &body)
	if err != nil {
		return "", problem.Internal(err)
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	tok, err := f.Signer.Sign(principal.Principal{ID: ServiceID, Kind: principal.KindService,
		RequestID: principal.FromContext(ctx).RequestID})
	if err != nil {
		return "", problem.Internal(err)
	}
	req.Header.Set(principal.Header, tok)
	var out struct {
		ID string `json:"id"`
	}
	if err := do(f.HTTP, req, "files", &out); err != nil {
		return "", err
	}
	if out.ID == "" {
		return "", problem.BadGateway("files answered without a file ID")
	}
	return out.ID, nil
}

// do sends req and decodes a 2xx JSON answer into out.
func do(hc *http.Client, req *http.Request, name string, out any) error {
	res, err := hc.Do(req)
	if err != nil {
		return problem.Unavailable(name + " unavailable").Wrap(err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, maxJSON))
		if res.StatusCode >= 500 || res.StatusCode == http.StatusTooManyRequests {
			return problem.Unavailable(name + " unavailable").Wrap(fmt.Errorf("status %d", res.StatusCode))
		}
		return problem.BadGateway(name + " answered an unexpected status").Wrap(fmt.Errorf("status %d", res.StatusCode))
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, maxJSON)).Decode(out); err != nil {
		return problem.BadGateway(name + " answered an invalid body").Wrap(err)
	}
	return nil
}
