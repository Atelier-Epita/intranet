package quote

import (
	"context"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Sorts are the sort orders of the quote list.
var Sorts = pagination.Sortable{
	"date":    {Key: "created_at"},
	"number":  {Key: "number"},
	"status":  {Key: "status"},
	"subject": {Key: "subject", Text: true},
	"total":   {Key: "totals.gross_cents"},
	"valid":   {Key: "valid_until"},
}

// Filter narrows a list. Statuses are OR-ed; Query searches the number, subject and customer name.
type Filter struct {
	Sort     *pagination.Order
	Scope    authzclient.Scope
	Site     string
	Project  string
	Customer string
	Order    string
	Statuses []string
	Query    string
}

// List returns a page of live quotes within the scope.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Quote, error) {
	q, err := s.Store.SearchFilter(ctx, f.Query, s.Store.Customers, "customer_id")
	if err != nil {
		return nil, err
	}
	d := store.Where([2]string{"site_id", f.Site}, [2]string{"project_id", f.Project}, [2]string{"customer_id", f.Customer},
		[2]string{"order_id", f.Order})
	d = store.And(mongox.NotDeleted(d), store.In("status", f.Statuses), access.ScopeFilter(f.Scope), q)
	return store.PageBy[Quote](ctx, s.Store.Quotes, d, f.Sort, after, limit)
}
