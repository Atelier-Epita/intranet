package payment_test

import (
	"context"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func TestReclassifyLegacyHistory(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	legacy := func(id, counterparty, remittance string, amount int64) payment.Transaction {
		return payment.Transaction{ID: id, AccountID: "acc1", SiteID: "paris", AmountCents: amount, Currency: "EUR",
			BookingDate: "2026-03-01", Counterparty: counterparty, Remittance: remittance, Status: payment.TxNew}
	}
	reviewed := legacy("a2", "LCL", "autre", -100)
	reviewed.Category, reviewed.CategoryReviewed = "frais-divers", true
	if _, err := e.Store.Transactions.InsertMany(context.Background(), []payment.Transaction{
		legacy("a1", "LCL", "FRAIS TENUE DE COMPTE", -2500), reviewed, legacy("a3", "Ville de Paris", "Subvention 2026", 90000),
	}); err != nil {
		t.Fatal(err)
	}
	page, err := e.Payments.Reclassify(ctx, "paris", "", 1)
	if err != nil || len(page) != 2 || page[0].ID != "a1" || page[1].ID != "a3" {
		t.Fatalf("first page %+v %v", page, err)
	}
	first, _ := e.Payments.LoadTransaction(ctx, "a1")
	if first.Category != "frais-bancaires" || !strings.HasPrefix(first.CounterpartyKey, "h1:") || first.CategoryReviewed {
		t.Fatalf("a1 %+v", first)
	}
	if untouched, _ := e.Payments.LoadTransaction(ctx, "a3"); untouched.Category != "" {
		t.Fatalf("a3 processed beyond the page: %+v", untouched)
	}
	if page, err = e.Payments.Reclassify(ctx, "paris", "a1", 10); err != nil || len(page) != 1 {
		t.Fatalf("second page %+v %v", page, err)
	}
	if last, _ := e.Payments.LoadTransaction(ctx, "a3"); last.Category != "subvention-exploitation" {
		t.Fatalf("a3 %+v", last)
	}
	if kept, _ := e.Payments.LoadTransaction(ctx, "a2"); kept.Category != "frais-divers" || !kept.CategoryReviewed {
		t.Fatalf("reviewed category overwritten: %+v", kept)
	}
	if len(e.Audits(t, "finance.payment.reclassify")) != 2 {
		t.Fatal("reclassification not audited")
	}
}

func TestProvisionalPaymentsFollowTheReview(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	c := e.Company(t)
	inv := e.Issued(t, c.ID, testenv.Line("Autre", 1, 50000, 2000))
	h := payment.Handler(e.Payments, testkit.Logger())
	for _, r := range []map[string]any{tx("p-1", 20000, "Acompte "+inv.Number), tx("p-2", 10000, "Acompte "+inv.Number), tx("p-3", 999, "???")} {
		if err := h(context.Background(), record(t, payment.EventImported, r)); err != nil {
			t.Fatal(err)
		}
	}
	got, err := e.Payments.Provisional(ctx, []string{inv.ID})
	if err != nil || got[inv.ID] != 30000 {
		t.Fatalf("provisional %v %v", got, err)
	}
	first, _ := e.Payments.LoadTransaction(ctx, "p-1")
	if _, err := e.Payments.Confirm(ctx, first, nil, ""); err != nil {
		t.Fatal(err)
	}
	if got, _ = e.Payments.Provisional(ctx, []string{inv.ID}); got[inv.ID] != 10000 {
		t.Fatalf("a confirmed transaction still counts as provisional: %v", got)
	}
	second, _ := e.Payments.LoadTransaction(ctx, "p-2")
	if err := e.Payments.Ignore(ctx, second); err != nil {
		t.Fatal(err)
	}
	if got, _ = e.Payments.Provisional(ctx, []string{inv.ID}); len(got) != 0 {
		t.Fatalf("an ignored transaction still counts as provisional: %v", got)
	}
	if got, err = e.Payments.Provisional(ctx, nil); err != nil || len(got) != 0 {
		t.Fatalf("no invoice: %v %v", got, err)
	}
}
