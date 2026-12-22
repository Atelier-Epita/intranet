package budget

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/finance/internal/ledger"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Statuses counted as committed (see packages purchase, expense and invoice).
var (
	committedPurchases = bson.A{"approved", "ordered", "partially_received", "received", "invoiced", "paid"}
	committedExpenses  = bson.A{"approved", "reimbursed"}
)

// share returns part × num / den (0 when den is 0).
func share(part, num, den int64) int64 {
	if den == 0 {
		return 0
	}
	return part * num / den
}

// documents returns the filter of the documents charged to b: explicitly linked, or (project
// budgets) linked to its project without an explicit budget.
func documents(b Budget) bson.D {
	or := bson.A{bson.D{{Key: "budget_id", Value: b.ID}}}
	if b.ProjectID != "" {
		or = append(or, bson.D{{Key: "project_id", Value: b.ProjectID}, {Key: "budget_id", Value: bson.D{{Key: "$in", Value: bson.A{nil, ""}}}}})
	}
	return bson.D{{Key: "deleted_at", Value: nil}, {Key: "site_id", Value: b.SiteID}, {Key: "$or", Value: or}}
}

// startMonth returns the first month of the fiscal year (January when the settings are unreadable).
func (s *Service) startMonth(ctx context.Context) int {
	cfg, err := s.Settings.Get(ctx)
	if err != nil {
		return 1
	}
	return cfg.FiscalYearStartMonth
}

// consume computes the consumption of b, for fiscal years starting in the given month.
func (s *Service) consume(ctx context.Context, b *Budget, month int) error {
	start, end := ledger.FiscalYearBounds(b.FiscalYear, month)
	next := end.AddDate(0, 0, 1)
	c := Consumption{}
	type purchase struct {
		Totals    money.Totals `bson:"totals"`
		PaidCents int64        `bson:"paid_cents"`
	}
	pf := append(documents(*b), bson.E{Key: "status", Value: bson.D{{Key: "$in", Value: committedPurchases}}},
		bson.E{Key: "created_at", Value: bson.D{{Key: "$gte", Value: start}, {Key: "$lt", Value: next}}})
	ps, err := mongox.Find[purchase](ctx, s.Store.Purchases, pf, options.Find().SetProjection(bson.D{{Key: "totals", Value: 1}, {Key: "paid_cents", Value: 1}}))
	if err != nil {
		return store.Problem(err, "budget")
	}
	for _, p := range ps {
		c.CommittedCents += p.Totals.NetCents
		c.PaidCents += share(p.PaidCents, p.Totals.NetCents, p.Totals.GrossCents)
	}
	type expense struct {
		AmountCents int64 `bson:"amount_cents"`
		VATCents    int64 `bson:"vat_cents"`
		PaidCents   int64 `bson:"paid_cents"`
	}
	dates := bson.D{{Key: "$gte", Value: start.Format(time.DateOnly)}, {Key: "$lte", Value: end.Format(time.DateOnly)}}
	ef := append(documents(*b), bson.E{Key: "status", Value: bson.D{{Key: "$in", Value: committedExpenses}}}, bson.E{Key: "date", Value: dates})
	es, err := mongox.Find[expense](ctx, s.Store.Expenses, ef)
	if err != nil {
		return store.Problem(err, "budget")
	}
	for _, e := range es {
		net := e.AmountCents - e.VATCents
		c.CommittedCents += net
		c.PaidCents += share(e.PaidCents, net, e.AmountCents)
	}
	if b.ProjectID != "" {
		type invoice struct {
			Kind   string       `bson:"kind"`
			Totals money.Totals `bson:"totals"`
		}
		inf := bson.D{{Key: "deleted_at", Value: nil}, {Key: "project_id", Value: b.ProjectID},
			{Key: "status", Value: bson.D{{Key: "$ne", Value: "draft"}}}, {Key: "issue_date", Value: dates}}
		is, err := mongox.Find[invoice](ctx, s.Store.Invoices, inf)
		if err != nil {
			return store.Problem(err, "budget")
		}
		for _, inv := range is {
			if inv.Kind == "credit_note" {
				c.RevenueCents -= inv.Totals.NetCents
			} else {
				c.RevenueCents += inv.Totals.NetCents
			}
		}
	}
	c.RemainingCents = b.AmountCents - c.CommittedCents
	b.Consumption = &c
	return nil
}
