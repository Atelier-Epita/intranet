// Package summary computes the key figures of the finance dashboard with aggregation pipelines:
// unpaid and overdue invoices, pending approvals.
package summary

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Unpaid sums the issued invoices left to settle.
type Unpaid struct {
	TotalCents   int64 `bson:"total_cents" json:"total_cents"`
	Count        int64 `bson:"count" json:"count"`
	OverdueCount int64 `bson:"overdue_count" json:"overdue_count"`
}

// Service reads the figures.
type Service struct {
	Store *store.Store
}

func unavailable(err error) error {
	return problem.Unavailable("finance store unavailable").Wrap(err)
}

// match returns the live documents of scope (and site when set) with extra conditions.
func match(scope authzclient.Scope, site string, extra ...bson.E) bson.D {
	d := bson.D{{Key: "deleted_at", Value: nil}}
	if site != "" {
		d = append(d, bson.E{Key: "site_id", Value: site})
	}
	d = append(d, extra...)
	if sc := access.ScopeFilter(scope); sc != nil {
		d = append(d, sc...)
	}
	return d
}

func aggregate[T any](ctx context.Context, c *mongo.Collection, pipeline mongo.Pipeline) ([]T, error) {
	cur, err := c.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, unavailable(fmt.Errorf("summary: %s: %w", c.Name(), err))
	}
	var out []T
	if err := cur.All(ctx, &out); err != nil {
		return nil, unavailable(fmt.Errorf("summary: %s: %w", c.Name(), err))
	}
	return out, nil
}

// Unpaid returns the amount left to settle on unpaid invoices of scope, their number and how many
// are overdue on date today (YYYY-MM-DD).
func (s *Service) Unpaid(ctx context.Context, scope authzclient.Scope, site, today string) (Unpaid, error) {
	due := bson.D{{Key: "$subtract", Value: bson.A{"$gross_cents", bson.D{{Key: "$add", Value: bson.A{"$paid_cents", "$credited_cents"}}}}}}
	overdue := bson.D{{Key: "$cond", Value: bson.A{bson.D{{Key: "$lt", Value: bson.A{"$due_date", today}}}, 1, 0}}}
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: match(scope, site, bson.E{Key: "kind", Value: invoice.KindInvoice},
			bson.E{Key: "status", Value: bson.D{{Key: "$in", Value: invoice.Unpaid}}})}},
		{{Key: "$group", Value: bson.D{{Key: "_id", Value: nil}, {Key: "total_cents", Value: bson.D{{Key: "$sum", Value: due}}},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}}, {Key: "overdue_count", Value: bson.D{{Key: "$sum", Value: overdue}}}}}},
	}
	out, err := aggregate[Unpaid](ctx, s.Store.Invoices, pipeline)
	if err != nil || len(out) == 0 {
		return Unpaid{}, err
	}
	return out[0], nil
}

// count returns the number of documents matching filter.
func (s *Service) count(ctx context.Context, c *mongo.Collection, filter bson.D) (int64, error) {
	out, err := aggregate[struct {
		N int64 `bson:"n"`
	}](ctx, c, mongo.Pipeline{{{Key: "$match", Value: filter}}, {{Key: "$count", Value: "n"}}})
	if err != nil || len(out) == 0 {
		return 0, err
	}
	return out[0].N, nil
}

// PendingPurchases counts the purchase requests awaiting a decision within the approver scope.
func (s *Service) PendingPurchases(ctx context.Context, scope authzclient.Scope, site string) (int64, error) {
	return s.count(ctx, s.Store.Purchases, match(scope, site, bson.E{Key: "status", Value: "requested"}))
}

// PendingExpenses counts the submitted claims the user may decide (own claims excluded).
func (s *Service) PendingExpenses(ctx context.Context, scope authzclient.Scope, site, userID string) (int64, error) {
	return s.count(ctx, s.Store.Expenses, match(scope, site, bson.E{Key: "status", Value: "submitted"},
		bson.E{Key: "requester_id", Value: bson.D{{Key: "$ne", Value: userID}}}))
}
