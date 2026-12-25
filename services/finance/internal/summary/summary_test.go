package summary_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/finance/internal/expense"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
	"github.com/Atelier-Epita/intranet/services/finance/internal/purchase"
	"github.com/Atelier-Epita/intranet/services/finance/internal/summary"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

var (
	paris = authzclient.Scope{Sites: []string{"paris"}}
	lyon  = authzclient.Scope{Sites: []string{"lyon"}}
)

func TestUnpaid(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	c := e.Company(t)
	a := e.Issued(t, c.ID, testenv.Line("Stickers", 1, 1000, 2000)) // 12.00, due 2026-11-06
	e.Issued(t, c.ID, testenv.Line("Affiches", 2, 1000, 2000))      // 24.00
	e.Draft(t, c.ID, "")
	if _, err := e.Payments.Record(ctx, payment.Input{SiteID: "paris", Date: "2026-10-08", Method: "transfer", Incoming: true,
		AmountCents: 500, Allocations: []payment.Allocation{{Kind: payment.KindInvoice, ID: a.ID, AmountCents: 500}}}); err != nil {
		t.Fatal(err)
	}
	s := &summary.Service{Store: e.Store}
	bg := context.Background()
	u, err := s.Unpaid(bg, paris, "", "2026-10-07")
	if err != nil || u.TotalCents != 700+2400 || u.Count != 2 || u.OverdueCount != 0 {
		t.Fatalf("unpaid %+v %v", u, err)
	}
	if u, _ = s.Unpaid(bg, paris, "paris", "2026-11-07"); u.OverdueCount != 2 {
		t.Fatalf("overdue %+v", u)
	}
	if u, _ = s.Unpaid(bg, lyon, "", "2026-11-07"); u != (summary.Unpaid{}) {
		t.Fatalf("other site %+v", u)
	}
	if u, _ = s.Unpaid(bg, paris, "lyon", "2026-11-07"); u.Count != 0 {
		t.Fatalf("site filter %+v", u)
	}
}

func TestPending(t *testing.T) {
	e := testenv.New(t)
	member, treasurer := testenv.As(testenv.Member), testenv.As(testenv.Treasurer)
	line := money.Line{Description: "PLA", Quantity: 1000, UnitPriceCents: 10000, VATRateBP: 2000}
	for range 2 {
		p, err := e.Purchases.Prepare(member, purchase.Input{SiteID: "paris", Title: "Filament", Lines: []purchase.Line{purchase.LineOf(line)}})
		if err == nil {
			_, err = e.Purchases.Create(member, p)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	in := expense.Input{SiteID: "paris", Title: "Taxi", Date: "2026-10-05", Category: "travel", AmountCents: 2400}
	for _, ctx := range []context.Context{member, treasurer} {
		x, err := e.Expenses.Prepare(ctx, in)
		if err == nil {
			x, err = e.Expenses.Create(ctx, x)
		}
		if err == nil {
			_, err = e.Expenses.Submit(ctx, x)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	s := &summary.Service{Store: e.Store}
	bg := context.Background()
	if n, err := s.PendingPurchases(bg, paris, "paris", testenv.Treasurer); err != nil || n != 2 {
		t.Fatalf("purchases %d %v", n, err)
	}
	if n, _ := s.PendingPurchases(bg, lyon, "", testenv.Treasurer); n != 0 {
		t.Fatal("purchases of another site")
	}
	if n, err := s.PendingExpenses(bg, paris, "", testenv.Treasurer); err != nil || n != 1 {
		t.Fatalf("expenses without own %d %v", n, err)
	}
}

func TestMonths(t *testing.T) {
	got := summary.Months("2026-02-15", 3)
	if len(got) != 3 || got[0] != "2025-12" || got[2] != "2026-02" {
		t.Fatalf("months %v", got)
	}
	if summary.Months("bad", 3) != nil || summary.Months("2026-02-15", 0) != nil {
		t.Fatal("invalid input")
	}
}

func TestChartSeries(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	c := e.Company(t)
	a := e.Issued(t, c.ID, testenv.Line("Stickers", 1, 1000, 2000)) // 12.00, due 2026-11-06
	rec := func(date string, incoming bool, cents int64, allocs []payment.Allocation) {
		t.Helper()
		if _, err := e.Payments.Record(ctx, payment.Input{SiteID: "paris", Date: date, Method: "transfer", Incoming: incoming,
			AmountCents: cents, Allocations: allocs}); err != nil {
			t.Fatal(err)
		}
	}
	rec("2026-09-10", true, 500, []payment.Allocation{{Kind: payment.KindInvoice, ID: a.ID, AmountCents: 500}})
	s := &summary.Service{Store: e.Store}
	bg := context.Background()

	// Bank transactions are the source of truth: unreconciled ones count, ignored ones do not.
	for i, tx := range []payment.Transaction{
		{AmountCents: -300, Status: payment.TxNew},
		{AmountCents: 400, Status: payment.TxIgnored},
	} {
		tx.ID, tx.SiteID, tx.BookingDate = fmt.Sprintf("tx%d", i), "paris", "2026-09-12"
		if _, err := e.Store.Transactions.InsertOne(bg, tx); err != nil {
			t.Fatal(err)
		}
	}
	flow, err := s.Cashflow(bg, paris, "", "2026-10-08", 3)
	if err != nil || len(flow) != 3 || flow[0].Month != "2026-08" || flow[1].OutCents != 300 || flow[1].InCents != 0 || flow[2].InCents != 0 {
		t.Fatalf("cashflow %+v %v", flow, err)
	}
	if flow, _ = s.Cashflow(bg, lyon, "", "2026-10-08", 3); flow[1].OutCents != 0 {
		t.Fatalf("other site %+v", flow)
	}

	for today, want := range map[string]string{"2026-11-06": summary.NotDue, "2026-11-20": summary.Late30, "2026-12-20": summary.Late60, "2027-03-01": summary.Late60p} {
		aging, err := s.Aging(bg, paris, "", today)
		if err != nil || len(aging) != 4 {
			t.Fatalf("aging %+v %v", aging, err)
		}
		for _, b := range aging {
			if (b.Key == want) != (b.Count == 1) || (b.Key == want && b.TotalCents != 700) {
				t.Fatalf("%s: bucket %+v", today, b)
			}
		}
	}

	member := testenv.As(testenv.Member)
	x, err := e.Expenses.Prepare(member, expense.Input{SiteID: "paris", Title: "Taxi", Date: "2026-10-05", Category: "travel", AmountCents: 2400})
	if err == nil {
		x, err = e.Expenses.Create(member, x)
	}
	if err == nil {
		x, err = e.Expenses.Submit(member, x)
	}
	if err == nil {
		_, err = e.Expenses.Decide(ctx, x, true, "")
	}
	if err != nil {
		t.Fatal(err)
	}
	spend, err := s.SpendByCategory(bg, paris, "", "2026-10-08", 3)
	if err != nil || len(spend) != 1 || spend[0].Category != "travel" || spend[0].TotalCents != 2400 {
		t.Fatalf("spend %+v %v", spend, err)
	}
}
