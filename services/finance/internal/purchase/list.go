package purchase

import (
	"context"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Sorts are the sort orders of the purchase list.
var Sorts = pagination.Sortable{
	"date":   {Key: "created_at"},
	"status": {Key: "status"},
	"title":  {Key: "title", Text: true},
	"total":  {Key: "totals.gross_cents"},
}

// Filter narrows a list; the requester always sees their own requests. Statuses are OR-ed;
// Query searches the title, the supplier invoice reference and the supplier name.
type Filter struct {
	Order     *pagination.Order
	Scope     authzclient.Scope
	UserID    string
	Mine      bool
	Site      string
	Project   string
	Statuses  []string
	Budget    string
	Requester string
	Query     string
}

// List returns a page of purchases.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Purchase, error) {
	q, err := s.Store.SearchFilter(ctx, f.Query, s.Store.Suppliers, "supplier_id")
	if err != nil {
		return nil, err
	}
	d := store.Where([2]string{"site_id", f.Site}, [2]string{"project_id", f.Project}, [2]string{"budget_id", f.Budget},
		[2]string{"requested_by", f.Requester})
	d = store.And(mongox.NotDeleted(d), store.In("status", f.Statuses), access.OwnFilter(f.Scope, "requested_by", f.UserID, f.Mine), q)
	return store.PageBy[Purchase](ctx, s.Store.Purchases, d, f.Order, after, limit)
}
