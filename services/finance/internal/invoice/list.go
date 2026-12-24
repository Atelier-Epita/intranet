package invoice

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Unpaid lists the statuses of issued invoices with an amount left to settle.
var Unpaid = []string{StatusIssued, StatusPartiallyPaid}

// Sorts are the sort orders of the invoice list; drafts have no date yet and count as the most recent.
var Sorts = pagination.Sortable{
	"date":     {Key: "issue_date", Missing: "9999-12-31"},
	"due_date": {Key: "due_date"},
	"number":   {Key: "number"},
	"status":   {Key: "status"},
	"subject":  {Key: "subject", Text: true},
	"total":    {Key: "totals.gross_cents"},
}

// Filter narrows a list. Statuses are OR-ed; Overdue keeps unpaid invoices due before today
// (service time zone); DueBefore / DueAfter bound the due date (inclusive, YYYY-MM-DD); Query
// searches the number, subject, credited number and customer name.
type Filter struct {
	Sort      *pagination.Order
	Scope     authzclient.Scope
	Site      string
	Project   string
	Customer  string
	Order     string
	Statuses  []string
	Kind      string
	Overdue   bool
	DueBefore string
	DueAfter  string
	Query     string
	// Transmissions are OR-ed states of the transmission to the approved platform.
	Transmissions []string
}

// Today returns the current date in the service time zone (YYYY-MM-DD).
func (s *Service) Today() string { return s.Clock.Now().In(s.TZ).Format(time.DateOnly) }

// List returns a page of live invoices within the scope.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Invoice, error) {
	q, err := s.Store.SearchFilter(ctx, f.Query, s.Store.Customers, "customer_id")
	if err != nil {
		return nil, err
	}
	var overdue, bounds, due bson.D
	if f.Overdue {
		overdue = bson.D{{Key: "kind", Value: KindInvoice}, {Key: "status", Value: bson.D{{Key: "$in", Value: Unpaid}}},
			{Key: "due_date", Value: bson.D{{Key: "$lt", Value: s.Today()}}}}
	}
	if f.DueBefore != "" {
		bounds = append(bounds, bson.E{Key: "$lte", Value: f.DueBefore})
	}
	if f.DueAfter != "" {
		bounds = append(bounds, bson.E{Key: "$gte", Value: f.DueAfter})
	}
	if len(bounds) > 0 {
		due = bson.D{{Key: "due_date", Value: bounds}}
	}
	d := store.Where([2]string{"site_id", f.Site}, [2]string{"project_id", f.Project}, [2]string{"customer_id", f.Customer},
		[2]string{"order_id", f.Order}, [2]string{"kind", f.Kind})
	d = store.And(mongox.NotDeleted(d), store.In("status", f.Statuses), store.In("transmission.state", f.Transmissions), overdue, due, access.ScopeFilter(f.Scope), q)
	return store.PageBy[Invoice](ctx, s.Store.Invoices, d, f.Sort, after, limit)
}
