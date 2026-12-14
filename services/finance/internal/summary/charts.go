package summary

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
)

// MonthFlow is the money received and paid out during one month (YYYY-MM).
type MonthFlow struct {
	Month    string `bson:"_id" json:"month"`
	InCents  int64  `bson:"in_cents" json:"in_cents"`
	OutCents int64  `bson:"out_cents" json:"out_cents"`
}

// AgingBucket is the amount left to settle on invoices whose due date falls in a range.
type AgingBucket struct {
	Key        string `json:"key"`
	TotalCents int64  `json:"total_cents"`
	Count      int64  `json:"count"`
}

// CategorySpend is the amount of approved expense claims of one category.
type CategorySpend struct {
	Category   string `bson:"_id" json:"category"`
	TotalCents int64  `bson:"total_cents" json:"total_cents"`
}

// Aging bucket keys, in display order.
const (
	NotDue  = "not_due"
	Late30  = "late_30"
	Late60  = "late_60"
	Late60p = "late_60_plus"
)

// Months returns the n months ending with the one of today (YYYY-MM-DD), oldest first.
func Months(today string, n int) []string {
	t, err := time.Parse(time.DateOnly, today)
	if err != nil || n < 1 {
		return nil
	}
	first := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	out := make([]string, n)
	for i := range out {
		out[n-1-i] = first.AddDate(0, -i, 0).Format("2006-01")
	}
	return out
}

// Cashflow sums bank transactions (the source of truth, reconciled or not, ignored ones excluded)
// per booking month over the n months ending with today's, zero-filled.
func (s *Service) Cashflow(ctx context.Context, scope authzclient.Scope, site, today string, n int) ([]MonthFlow, error) {
	months := Months(today, n)
	if len(months) == 0 {
		return nil, nil
	}
	month := bson.D{{Key: "$substrCP", Value: bson.A{"$booking_date", 0, 7}}}
	sum := func(op string) bson.D {
		return bson.D{{Key: "$sum", Value: bson.D{{Key: "$cond", Value: bson.A{
			bson.D{{Key: op, Value: bson.A{"$amount_cents", 0}}}, bson.D{{Key: "$abs", Value: "$amount_cents"}}, 0}}}}}
	}
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: match(scope, site,
			bson.E{Key: "status", Value: bson.D{{Key: "$ne", Value: "ignored"}}},
			bson.E{Key: "booking_date", Value: bson.D{{Key: "$gte", Value: months[0] + "-01"}, {Key: "$lte", Value: months[len(months)-1] + "-31"}}})}},
		{{Key: "$group", Value: bson.D{{Key: "_id", Value: month}, {Key: "in_cents", Value: sum("$gt")}, {Key: "out_cents", Value: sum("$lt")}}}},
	}
	rows, err := aggregate[MonthFlow](ctx, s.Store.Transactions, pipeline)
	if err != nil {
		return nil, err
	}
	by := make(map[string]MonthFlow, len(rows))
	for _, r := range rows {
		by[r.Month] = r
	}
	out := make([]MonthFlow, len(months))
	for i, m := range months {
		out[i] = MonthFlow{Month: m, InCents: by[m].InCents, OutCents: by[m].OutCents}
	}
	return out, nil
}

// Aging splits the amount left to settle by how late the invoices are on date today.
func (s *Service) Aging(ctx context.Context, scope authzclient.Scope, site, today string) ([]AgingBucket, error) {
	t, err := time.Parse(time.DateOnly, today)
	if err != nil {
		return nil, err
	}
	d30, d60 := t.AddDate(0, 0, -30).Format(time.DateOnly), t.AddDate(0, 0, -60).Format(time.DateOnly)
	due := bson.D{{Key: "$subtract", Value: bson.A{"$gross_cents", bson.D{{Key: "$add", Value: bson.A{"$paid_cents", "$credited_cents"}}}}}}
	bucket := bson.D{{Key: "$switch", Value: bson.D{
		{Key: "branches", Value: bson.A{
			bson.D{{Key: "case", Value: bson.D{{Key: "$gte", Value: bson.A{"$due_date", today}}}}, {Key: "then", Value: NotDue}},
			bson.D{{Key: "case", Value: bson.D{{Key: "$gte", Value: bson.A{"$due_date", d30}}}}, {Key: "then", Value: Late30}},
			bson.D{{Key: "case", Value: bson.D{{Key: "$gte", Value: bson.A{"$due_date", d60}}}}, {Key: "then", Value: Late60}},
		}},
		{Key: "default", Value: Late60p},
	}}}
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: match(scope, site, bson.E{Key: "kind", Value: invoice.KindInvoice},
			bson.E{Key: "status", Value: bson.D{{Key: "$in", Value: invoice.Unpaid}}})}},
		{{Key: "$group", Value: bson.D{{Key: "_id", Value: bucket}, {Key: "total_cents", Value: bson.D{{Key: "$sum", Value: due}}},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}}}}},
	}
	rows, err := aggregate[struct {
		Key        string `bson:"_id"`
		TotalCents int64  `bson:"total_cents"`
		Count      int64  `bson:"count"`
	}](ctx, s.Store.Invoices, pipeline)
	if err != nil {
		return nil, err
	}
	out := []AgingBucket{{Key: NotDue}, {Key: Late30}, {Key: Late60}, {Key: Late60p}}
	for _, r := range rows {
		for i := range out {
			if out[i].Key == r.Key {
				out[i].TotalCents, out[i].Count = r.TotalCents, r.Count
			}
		}
	}
	return out, nil
}

// SpendByCategory sums the approved or reimbursed expense claims dated within the n months ending
// with today's, largest first.
func (s *Service) SpendByCategory(ctx context.Context, scope authzclient.Scope, site, today string, n int) ([]CategorySpend, error) {
	months := Months(today, n)
	if len(months) == 0 {
		return nil, nil
	}
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: match(scope, site, bson.E{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{"approved", "reimbursed"}}}},
			bson.E{Key: "date", Value: bson.D{{Key: "$gte", Value: months[0] + "-01"}, {Key: "$lte", Value: months[len(months)-1] + "-31"}}})}},
		{{Key: "$group", Value: bson.D{{Key: "_id", Value: "$category"}, {Key: "total_cents", Value: bson.D{{Key: "$sum", Value: "$amount_cents"}}}}}},
		{{Key: "$sort", Value: bson.D{{Key: "total_cents", Value: -1}}}},
	}
	return aggregate[CategorySpend](ctx, s.Store.Expenses, pipeline)
}
