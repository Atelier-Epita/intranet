// Package files archives signed documents through the files service with the service identity.
package files

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/services/signatures/internal/store"
)

// Client uploads files attached to an owner resource.
type Client struct {
	api *svcclient.Client
	url string
}

// New returns a client of the files service at baseURL.
func New(baseURL string, signer principal.TokenSigner) *Client {
	c := svcclient.New("files", baseURL, svcclient.Service(signer, store.Service))
	c.HTTP.Timeout = time.Minute
	return &Client{api: c, url: strings.TrimRight(baseURL, "/") + "/v1/files"}
}

// Upload stores data attached to owner and returns the file ID.
func (f *Client) Upload(ctx context.Context, owner string, parents []string, name, purpose string, data []byte) (string, error) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	err := errors.Join(w.WriteField("owner", owner), w.WriteField("purpose", purpose))
	if len(parents) > 0 {
		err = errors.Join(err, w.WriteField("parents", strings.Join(parents, ",")))
	}
	var part io.Writer
	if err == nil {
		part, err = w.CreateFormFile("file", name)
	}
	if err == nil {
		_, err = part.Write(data)
	}
	if err = errors.Join(err, w.Close()); err != nil {
		return "", problem.Internal(err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, f.url, &body)
	if err != nil {
		return "", problem.Internal(err)
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	var out struct {
		ID string `json:"id"`
	}
	err = f.api.Do(req, &out)
	switch {
	case errors.Is(err, svcclient.ErrForbidden), errors.Is(err, svcclient.ErrNotFound):
		return "", problem.BadGateway("files refused the document").Wrap(err)
	case err != nil:
		return "", err
	case out.ID == "":
		return "", problem.BadGateway("files answered an invalid body")
	}
	return out.ID, nil
}
