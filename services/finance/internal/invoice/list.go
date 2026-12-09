package invoice

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Unpaid lists the statuses of issued invoices with an amount left to settle.
var Unpaid = []string{StatusIssued, StatusPartiallyPaid}

// Filter narrows a list. Statuses are OR-ed; Overdue keeps unpaid invoices due before today
// (service time zone); DueBefore / DueAfter bound the due date (inclusive, YYYY-MM-DD); Query
// searches the number, subject, credited number and customer name.
type Filter struct {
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
}

// Today returns the current date in the service time zone (YYYY-MM-DD).
func (s *Service) Today() string { return s.now().In(s.tz()).Format(time.DateOnly) }

// OverdueFilter returns the conditions of overdue invoices on date today.
func OverdueFilter(today string) bson.D {
	return bson.D{{Key: "kind", Value: KindInvoice}, {Key: "status", Value: bson.D{{Key: "$in", Value: Unpaid}}},
		{Key: "due_date", Value: bson.D{{Key: "$lt", Value: today}}}}
}

// List returns a page of live invoices within the scope.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Invoice, error) {
	d := mongox.NotDeleted(bson.D{})
	for _, kv := range [][2]string{{"site_id", f.Site}, {"project_id", f.Project}, {"customer_id", f.Customer}, {"order_id", f.Order}, {"kind", f.Kind}} {
		if kv[1] != "" {
			d = append(d, bson.E{Key: kv[0], Value: kv[1]})
		}
	}
	and := bson.A{}
	if len(f.Statuses) > 0 {
		and = append(and, bson.D{{Key: "status", Value: bson.D{{Key: "$in", Value: f.Statuses}}}})
	}
	if f.Overdue {
		and = append(and, OverdueFilter(s.Today()))
	}
	due := bson.D{}
	if f.DueBefore != "" {
		due = append(due, bson.E{Key: "$lte", Value: f.DueBefore})
	}
	if f.DueAfter != "" {
		due = append(due, bson.E{Key: "$gte", Value: f.DueAfter})
	}
	if len(due) > 0 {
		and = append(and, bson.D{{Key: "due_date", Value: due}})
	}
	if sc := access.ScopeFilter(f.Scope); sc != nil {
		and = append(and, sc)
	}
	if f.Query != "" {
		q, err := s.Store.SearchFilter(ctx, f.Query, s.Store.Customers, "customer_id")
		if err != nil {
			return nil, unavailable(err)
		}
		and = append(and, q)
	}
	if len(and) > 0 {
		d = append(d, bson.E{Key: "$and", Value: and})
	}
	out, err := store.Page[Invoice](ctx, s.Store.Invoices, d, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}
