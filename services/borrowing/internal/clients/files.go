package clients

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// File is the subset of files service metadata borrowing checks.
type File struct {
	ID          string `json:"id"`
	Owner       string `json:"owner"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
}

// Files reads file metadata and content with the caller principal.
type Files struct {
	BaseURL string
	HTTP    *http.Client
}

func (f *Files) getJSON(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(f.BaseURL, "/")+path, nil)
	if err != nil {
		return problem.Internal(err)
	}
	forward(ctx, req)
	return doJSON(f.HTTP, req, "files", out)
}

// Get returns file metadata.
func (f *Files) Get(ctx context.Context, id string) (File, error) {
	var out File
	err := f.getJSON(ctx, "/v1/files/"+url.PathEscape(id), &out)
	return out, err
}

// Download fetches the original variant of a file through a short-lived presigned URL.
func (f *Files) Download(ctx context.Context, id string, maxBytes int64) ([]byte, error) {
	var u struct {
		URL string `json:"url"`
	}
	if err := f.getJSON(ctx, "/v1/files/"+url.PathEscape(id)+"/url?variant=original", &u); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.URL, nil)
	if err != nil {
		return nil, problem.BadGateway("files answered an invalid URL").Wrap(err)
	}
	res, err := f.HTTP.Do(req)
	if err != nil {
		return nil, problem.Unavailable("file storage unavailable").Wrap(err)
	}
	defer func() { _ = res.Body.Close() }()
	if err := statusErr(res, "file storage"); err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, maxBytes+1))
	if err != nil {
		return nil, problem.Unavailable("file storage unavailable").Wrap(err)
	}
	if int64(len(data)) > maxBytes {
		return nil, problem.PayloadTooLarge("photo is too large")
	}
	return data, nil
}
