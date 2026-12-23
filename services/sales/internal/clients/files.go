package clients

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
)

// Files reads the metadata of files on behalf of the caller.
type Files struct{ api *svcclient.Client }

// NewFiles returns a client of the files service at base.
func NewFiles(base string) *Files {
	return &Files{api: svcclient.New("files", base, svcclient.Caller)}
}

// Stat returns the metadata of a file, a 404 problem when the caller may not read it.
func (f *Files) Stat(ctx context.Context, id string) (order.File, error) {
	var out order.File
	err := f.api.Call(ctx, http.MethodGet, "/v1/files/"+url.PathEscape(id), nil, &out)
	if errors.Is(err, svcclient.ErrNotFound) || errors.Is(err, svcclient.ErrForbidden) {
		return out, problem.NotFound("file_not_found", "file not found")
	}
	return out, err
}
