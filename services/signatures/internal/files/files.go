// Package files archives signed documents through the files service with the service identity.
package files

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// ServiceID is the principal ID of the signatures service.
const ServiceID = "signatures"

const maxJSON = 1 << 20

// Client uploads files attached to an owner resource.
type Client struct {
	BaseURL string
	HTTP    *http.Client
	Signer  *principal.Signer
}

// Upload stores data attached to owner and returns the file ID.
func (f *Client) Upload(ctx context.Context, owner string, parents []string, name, purpose string, data []byte) (string, error) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	err := w.WriteField("owner", owner)
	if err == nil {
		err = w.WriteField("purpose", purpose)
	}
	if err == nil && len(parents) > 0 {
		err = w.WriteField("parents", strings.Join(parents, ","))
	}
	if err == nil {
		var part io.Writer
		if part, err = w.CreateFormFile("file", name); err == nil {
			_, err = part.Write(data)
		}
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
	res, err := f.HTTP.Do(req)
	if err != nil {
		return "", problem.Unavailable("files unavailable").Wrap(err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, maxJSON))
		if res.StatusCode >= 500 || res.StatusCode == http.StatusTooManyRequests {
			return "", problem.Unavailable("files unavailable").Wrap(fmt.Errorf("status %d", res.StatusCode))
		}
		return "", problem.BadGateway("files refused the document").Wrap(fmt.Errorf("status %d", res.StatusCode))
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, maxJSON)).Decode(&out); err != nil || out.ID == "" {
		return "", problem.BadGateway("files answered an invalid body")
	}
	return out.ID, nil
}
