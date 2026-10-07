package invoice_test

import (
	"context"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func TestListFilters(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	acme, elodie := e.Company(t), e.Individual(t)
	first := e.Issued(t, acme.ID)
	second := e.Issued(t, elodie.ID)
	draft := e.Draft(t, acme.ID, "")
	all := authzclient.Scope{Sites: []string{"paris"}}
	ids := func(f invoice.Filter) []string {
		t.Helper()
		f.Scope = all
		out, err := e.Invoices.List(ctx, f, "", 10)
		if err != nil {
			t.Fatal(err)
		}
		got := make([]string, len(out))
		for i, inv := range out {
			got[i] = inv.ID
		}
		return got
	}
	same := func(name string, got []string, want ...string) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("%s: got %v, want %v", name, got, want)
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("%s: got %v, want %v", name, got, want)
			}
		}
	}
	same("statuses", ids(invoice.Filter{Statuses: []string{invoice.StatusDraft, invoice.StatusIssued}}), first.ID, second.ID, draft.ID)
	same("issued", ids(invoice.Filter{Statuses: []string{invoice.StatusIssued}}), first.ID, second.ID)
	// Due 2026-11-06: not overdue on the due date, overdue the day after (Europe/Paris).
	same("not yet overdue", ids(invoice.Filter{Overdue: true}))
	e.Clock.Set(time.Date(2026, 11, 6, 22, 30, 0, 0, time.UTC)) // 2026-11-06 23:30 in Paris
	same("due today", ids(invoice.Filter{Overdue: true}))
	e.Clock.Set(time.Date(2026, 11, 6, 23, 30, 0, 0, time.UTC)) // 2026-11-07 00:30 in Paris
	if e.Invoices.Today() != "2026-11-07" {
		t.Fatalf("today %s", e.Invoices.Today())
	}
	same("overdue", ids(invoice.Filter{Overdue: true}), first.ID, second.ID)
	same("overdue of a customer", ids(invoice.Filter{Overdue: true, Customer: elodie.ID}), second.ID)
	same("due before", ids(invoice.Filter{DueBefore: "2026-11-06"}), first.ID, second.ID)
	same("due after", ids(invoice.Filter{DueAfter: "2026-11-07"}))
	same("due window", ids(invoice.Filter{DueAfter: "2026-11-01", DueBefore: "2026-11-30"}), first.ID, second.ID)
	// Search: number, subject, customer name (encrypted individuals through the blind index).
	same("customer", ids(invoice.Filter{Query: "acme"}), first.ID, draft.ID)
	same("individual", ids(invoice.Filter{Query: "Élodie"}), second.ID)
	same("number", ids(invoice.Filter{Query: second.Number}), second.ID)
	same("number suffix", ids(invoice.Filter{Query: "0001"}), first.ID)
	same("subject", ids(invoice.Filter{Query: "presta"}), first.ID, second.ID, draft.ID)
	same("unknown", ids(invoice.Filter{Query: "zzz"}))
	same("no token", ids(invoice.Filter{Query: "--"}))
	same("search and status", ids(invoice.Filter{Query: "acme", Statuses: []string{invoice.StatusDraft}}), draft.ID)
}

func TestBackfillSearch(t *testing.T) {
	e := testenv.New(t)
	bg := context.Background()
	inv := e.Issued(t, e.Company(t).ID)
	if _, err := e.Store.Invoices.UpdateOne(bg, store.ByID(inv.ID), bson.D{{Key: "$unset", Value: bson.D{{Key: "search_terms", Value: 1}}}}); err != nil {
		t.Fatal(err)
	}
	find := func() int {
		out, err := e.Invoices.List(bg, invoice.Filter{Scope: authzclient.Scope{All: true}, Query: inv.Number}, "", 10)
		if err != nil {
			t.Fatal(err)
		}
		return len(out)
	}
	if find() != 0 {
		t.Fatal("found without terms")
	}
	if n, err := e.Store.BackfillSearch(bg); err != nil || n != 1 {
		t.Fatalf("backfill %d %v", n, err)
	}
	if n, _ := e.Store.BackfillSearch(bg); n != 0 || find() != 1 {
		t.Fatalf("after backfill %d", n)
	}
	var bare store.Store
	if f, err := bare.SearchFilter(bg, "x", nil, ""); err != nil || len(f) != 1 || bare.Terms("x") != nil {
		t.Fatalf("no index %v", f)
	}
	if n, err := bare.BackfillSearch(bg); n != 0 || err != nil {
		t.Fatal("backfill without index")
	}
}
