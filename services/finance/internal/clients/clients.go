// Package clients calls the services finance depends on with the service identity: authz
// (organisation settings, the seller identity) and files (invoice PDF archiving).
package clients

import (
	"bytes"
	"context"
	"errors"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
)

func newClient(name, baseURL string, signer principal.TokenSigner) *svcclient.Client {
	c := svcclient.New(name, baseURL, svcclient.Service(signer, "finance"))
	c.HTTP.Timeout = 30 * time.Second
	return c
}

// refused reports a 401, 403 or 404 as a failure of the called service: the user did nothing wrong.
func refused(name string, err error) error {
	if errors.Is(err, svcclient.ErrNotFound) || errors.Is(err, svcclient.ErrForbidden) {
		return problem.BadGateway(name + " answered an unexpected status").Wrap(err)
	}
	return err
}

// Organization is the seller identity from the authz organisation settings.
type Organization struct {
	AssociationName string `json:"association_name"`
	LegalName       string `json:"legal_name"`
	SIRET           string `json:"siret"`
	Address         string `json:"address"`
	ContactEmail    string `json:"contact_email"`
}

// Authz reads the full organisation settings.
type Authz struct{ api *svcclient.Client }

// NewAuthz returns a client of the authz service at baseURL.
func NewAuthz(baseURL string, signer principal.TokenSigner) *Authz {
	return &Authz{newClient("authz", baseURL, signer)}
}

// Organization returns the organisation settings.
func (a *Authz) Organization(ctx context.Context) (Organization, error) {
	var out Organization
	err := a.api.Call(ctx, http.MethodGet, "/v1/authz/settings/organization", nil, &out)
	return out, refused("authz", err)
}

// Files archives documents through the files service.
type Files struct {
	api *svcclient.Client
	url string
}

// NewFiles returns a client of the files service at baseURL.
func NewFiles(baseURL string, signer principal.TokenSigner) *Files {
	return &Files{api: newClient("files", baseURL, signer), url: strings.TrimRight(baseURL, "/") + "/v1/files"}
}

// Upload stores data attached to owner and returns the file ID.
func (f *Files) Upload(ctx context.Context, owner string, parents []string, name, purpose string, data []byte) (string, error) {
	// Writes to a bytes.Buffer cannot fail.
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	_ = w.WriteField("owner", owner)
	_ = w.WriteField("purpose", purpose)
	for _, p := range parents {
		_ = w.WriteField("parents", p)
	}
	part, _ := w.CreateFormFile("file", name)
	_, _ = part.Write(data)
	_ = w.Close()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, f.url, &body)
	if err != nil {
		return "", problem.Internal(err)
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	var out struct {
		ID string `json:"id"`
	}
	if err := f.api.Do(req, &out); err != nil {
		return "", refused("files", err)
	}
	if out.ID == "" {
		return "", problem.BadGateway("files answered without a file ID")
	}
	return out.ID, nil
}
