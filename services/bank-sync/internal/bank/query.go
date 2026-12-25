package bank

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// scoped restricts d to the sites of scope, or to the given IDs matched on idKey.
func scoped(d bson.D, scope authzclient.Scope, idKey string) bson.D {
	if scope.All {
		return d
	}
	or := bson.A{}
	if len(scope.Sites) > 0 {
		or = append(or, bson.D{{Key: "site_id", Value: bson.D{{Key: "$in", Value: scope.Sites}}}})
	}
	if len(scope.IDs) > 0 && idKey != "" {
		or = append(or, bson.D{{Key: idKey, Value: bson.D{{Key: "$in", Value: scope.IDs}}}})
	}
	if len(or) == 0 {
		or = append(or, bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: bson.A{}}}}})
	}
	return append(d, bson.E{Key: "$or", Value: or})
}

func add(d bson.D, key, v string) bson.D {
	if v != "" {
		d = append(d, bson.E{Key: key, Value: v})
	}
	return d
}

// ConnectionFilter narrows a connection list (Scope from finance.account.read, site level only).
type ConnectionFilter struct {
	Scope  authzclient.Scope
	Site   string
	Status string
}

// Connections returns up to limit live connections after the given ID.
func (s *Service) Connections(ctx context.Context, f ConnectionFilter, after string, limit int) ([]Connection, error) {
	d := add(add(bson.D{{Key: "deleted_at", Value: nil}}, "site_id", f.Site), "status", f.Status)
	out, err := mongox.Page[Connection](ctx, s.Store.Connections, scoped(d, f.Scope, ""), after, limit)
	return out, unavailable(err)
}

// AccountFilter narrows an account list.
type AccountFilter struct {
	Scope      authzclient.Scope
	Site       string
	Connection string
	Status     string
}

// Accounts returns up to limit accounts after the given ID.
func (s *Service) Accounts(ctx context.Context, f AccountFilter, after string, limit int) ([]Account, error) {
	d := add(add(add(bson.D{}, "site_id", f.Site), "connection_id", f.Connection), "status", f.Status)
	out, err := mongox.Page[Account](ctx, s.Store.Accounts, scoped(d, f.Scope, "_id"), after, limit)
	return out, unavailable(err)
}

// TxSorts are the sort orders of the transaction list, instead of the default one.
var TxSorts = pagination.Sortable{
	"amount":       {Key: "amount_cents"},
	"counterparty": {Key: "counterparty", Text: true},
	"date":         {Key: "booking_date"},
}

// TxFilter narrows a transaction list. From and To are inclusive ISO dates; Direction is
// "credit" or "debit".
type TxFilter struct {
	Order     *pagination.Order
	Scope     authzclient.Scope
	Site      string
	Account   string
	From      string
	To        string
	Direction string
}

func validDate(s string) bool {
	_, err := time.Parse(time.DateOnly, s)
	return err == nil
}

func (f TxFilter) bson() (bson.D, error) {
	fields := map[string]string{}
	d := add(add(bson.D{}, "site_id", f.Site), "account_id", f.Account)
	dates := bson.D{}
	if f.From != "" {
		if !validDate(f.From) {
			fields["from"] = "YYYY-MM-DD expected"
		}
		dates = append(dates, bson.E{Key: "$gte", Value: f.From})
	}
	if f.To != "" {
		if !validDate(f.To) {
			fields["to"] = "YYYY-MM-DD expected"
		}
		dates = append(dates, bson.E{Key: "$lte", Value: f.To})
	}
	if len(dates) > 0 {
		d = append(d, bson.E{Key: "booking_date", Value: dates})
	}
	switch f.Direction {
	case "":
	case "credit":
		d = append(d, bson.E{Key: "amount_cents", Value: bson.D{{Key: "$gt", Value: 0}}})
	case "debit":
		d = append(d, bson.E{Key: "amount_cents", Value: bson.D{{Key: "$lt", Value: 0}}})
	default:
		fields["direction"] = "credit or debit"
	}
	return scoped(d, f.Scope, "account_id"), problem.Invalid(fields)
}

// Transactions returns up to limit transactions after the cursor (Key is the booking date), newest
// booking date first.
func (s *Service) Transactions(ctx context.Context, f TxFilter, after *pagination.Cursor, limit int) ([]Transaction, error) {
	d, err := f.bson()
	if err != nil {
		return nil, err
	}
	if f.Order != nil {
		out, err := mongox.PageBy[Transaction](ctx, s.Store.Transactions, d, f.Order, "", limit)
		return out, unavailable(err)
	}
	if after != nil {
		d = append(d, bson.E{Key: "$and", Value: bson.A{bson.D{{Key: "$or", Value: bson.A{
			bson.D{{Key: "booking_date", Value: bson.D{{Key: "$lt", Value: after.Key}}}},
			bson.D{{Key: "booking_date", Value: after.Key}, {Key: "_id", Value: bson.D{{Key: "$lt", Value: after.ID}}}},
		}}}}})
	}
	out, err := mongox.Find[Transaction](ctx, s.Store.Transactions, d, options.Find().
		SetSort(bson.D{{Key: "booking_date", Value: -1}, {Key: "_id", Value: -1}}).SetLimit(int64(limit)))
	for i := 0; err == nil && i < len(out); i++ {
		out[i], err = s.openTexts(ctx, out[i])
	}
	return out, unavailable(err)
}
