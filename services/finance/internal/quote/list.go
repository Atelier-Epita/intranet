package quote

import (
	"context"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Filter narrows a list. Statuses are OR-ed; Query searches the number, subject and customer name.
type Filter struct {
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
	return store.Page[Quote](ctx, s.Store.Quotes, d, after, limit)
}
