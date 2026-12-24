package api

import (
	"fmt"
	"maps"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/finance/internal/budget"
	"github.com/Atelier-Epita/intranet/services/finance/internal/einvoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/expense"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
	"github.com/Atelier-Epita/intranet/services/finance/internal/purchase"
	"github.com/Atelier-Epita/intranet/services/finance/internal/quote"
)

func TestSortedLists(t *testing.T) {
	x := newHarness(t)
	s := x.env.Store
	for _, tc := range []struct {
		path  string
		coll  *mongo.Collection
		sorts pagination.Sortable
	}{
		{"customers", s.Customers, party.Sorts}, {"suppliers", s.Suppliers, party.Sorts}, {"quotes", s.Quotes, quote.Sorts},
		{"invoices", s.Invoices, invoice.Sorts}, {"purchases", s.Purchases, purchase.Sorts}, {"expenses", s.Expenses, expense.Sorts},
		{"budgets", s.Budgets, budget.Sorts}, {"payments?site=paris", s.Payments, payment.Sorts},
		{"bank-transactions?site=paris", s.Transactions, payment.TxSorts}, {"received-invoices", s.Received, einvoice.Sorts},
	} {
		// The third document has none of the compared fields.
		docs := []any{}
		for i, name := range []string{"bois", "Âtre", ""} {
			d := bson.M{"_id": fmt.Sprintf("01J9ZQ3V5W6X7Y8Z9A0B1C2D%02d", i), "site_id": "paris", "deleted_at": nil,
				"flow_id": name, "number": fmt.Sprint("N", i), "bank_transaction_id": fmt.Sprint("b", i)}
			if name != "" {
				date := fmt.Sprint("202", 6-i, "-01-01")
				total := bson.M{"gross_cents": int64(100 * i)}
				fields := bson.M{"name": name, "title": name, "subject": name, "status": "draft", "totals": total,
					"date": date, "issue_date": date, "due_date": date, "booking_date": date, "amount_cents": int64(i),
					"invoice":    bson.M{"issue_date": date, "gross_cents": int64(i), "seller": bson.M{"name": name}},
					"created_at": time.Date(2020+i, 1, 1, 0, 0, 0, 0, time.UTC), "fiscal_year": 2020 + i}
				maps.Copy(d, fields)
			}
			docs = append(docs, d)
		}
		if _, err := tc.coll.InsertMany(t.Context(), docs); err != nil {
			t.Fatal(tc.path, err)
		}
		testkit.CheckSorts(t, x.API, treasurer, "/v1/finance/"+tc.path, tc.sorts)
	}
}
