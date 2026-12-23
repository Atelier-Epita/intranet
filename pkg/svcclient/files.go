package svcclient

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

const filesTimeout = 30 * time.Second

// Files reads files as the caller.
type Files struct{ client, content *Client }

// NewFiles returns a client of the files service at baseURL, downloading at most maxBytes per file.
func NewFiles(baseURL string, maxBytes int64) *Files {
	client, content := New("files", baseURL, Caller), New("files", baseURL, Caller)
	content.HTTP.Timeout, content.MaxBody = filesTimeout, maxBytes+1
	return &Files{client: client, content: content}
}

// Owner returns the ARN of the resource a file is attached to.
func (f *Files) Owner(ctx context.Context, id string) (string, error) {
	var out struct {
		Owner string `json:"owner"`
	}
	err := f.client.Call(ctx, http.MethodGet, "/v1/files/"+url.PathEscape(id), nil, &out)
	return out.Owner, err
}

// Download reads the original of a file through the files service: the presigned URLs it gives to
// browsers lead to the public address of the storage, which services may not reach.
func (f *Files) Download(ctx context.Context, id string) ([]byte, error) {
	var data []byte
	if err := f.content.Call(ctx, http.MethodGet, "/internal/v1/files/"+url.PathEscape(id)+"/content", nil, &data); err != nil {
		return nil, err
	}
	if int64(len(data)) >= f.content.MaxBody {
		return nil, problem.PayloadTooLarge("file is too large")
	}
	return data, nil
}
