package clients

import (
	"context"
	"net/http"
	"net/url"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Sales calls the sales REST API with the devices service principal, to render the labels of
// production items.
type Sales struct {
	BaseURL string
	HTTP    *http.Client
	Signer  Signer
}

// LabelSVG renders the label of a production item.
func (s *Sales) LabelSVG(ctx context.Context, itemID, template string) ([]byte, error) {
	tok, err := ServiceToken(s.Signer, ctx)
	if err != nil {
		return nil, problem.Internal(err)
	}
	path := "/v1/sales/items/" + url.PathEscape(itemID) + "/label.svg"
	if template != "" {
		path += "?template=" + url.QueryEscape(template)
	}
	return call(ctx, s.HTTP, "sales", http.MethodGet, join(s.BaseURL, path), tok, nil)
}
