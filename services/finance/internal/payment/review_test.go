package payment_test

import (
	"context"
	"testing"

	"github.com/Atelier-Epita/intranet/services/finance/internal/category"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func TestCategoryIsEffectiveUntilReviewed(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	h := payment.Handler(e.Payments, testenv.Logger())
	first := tx("c-1", -2500, "FRAIS TENUE DE COMPTE")
	first["counterparty"] = "LCL"
	second := tx("c-2", -2700, "Autre libellé")
	second["counterparty"] = "LCL"
	for _, m := range []map[string]any{first, second} {
		if err := h(context.Background(), record(t, payment.EventImported, m)); err != nil {
			t.Fatal(err)
		}
	}
	got, _ := e.Payments.LoadTransaction(ctx, "c-1")
	if got.Category != "frais-bancaires" || got.CategoryReviewed || len(got.CategorySuggestions) == 0 {
		t.Fatalf("provisional category %+v", got)
	}
	if err := e.Payments.SetCategory(ctx, got, "nope"); code(err) != "validation_failed" {
		t.Fatalf("unknown category: %v", err)
	}
	if err := e.Payments.SetCategory(ctx, got, "autres-abonnements"); err != nil {
		t.Fatal(err)
	}
	got, _ = e.Payments.LoadTransaction(ctx, "c-1")
	if got.Category != "autres-abonnements" || !got.CategoryReviewed || got.CategoryReviewedBy != testenv.Treasurer {
		t.Fatalf("reviewed %+v", got)
	}
	if len(e.Audits(t, "finance.payment.categorize_transaction")) != 1 {
		t.Fatal("categorisation not audited")
	}
	third := tx("c-3", -900, "libellé sans mot clé")
	third["counterparty"] = "LCL"
	if err := h(context.Background(), record(t, payment.EventImported, third)); err != nil {
		t.Fatal(err)
	}
	learned, _ := e.Payments.LoadTransaction(ctx, "c-3")
	if learned.Category != "autres-abonnements" || learned.CategorySuggestions[0].Reason != "history" {
		t.Fatalf("history category %+v", learned)
	}
	pending, _ := e.Payments.ListTransactions(ctx, payment.TxFilter{Sites: []string{"paris"}, PendingReview: true}, "", 10)
	if len(pending) != 3 {
		t.Fatalf("pending review %d", len(pending))
	}
	cats, err := e.Categories.List(ctx)
	if err != nil || len(cats) != len(category.Defaults) {
		t.Fatalf("seeded %d categories: %v", len(cats), err)
	}
	if err := e.Categories.Seed(ctx); err != nil {
		t.Fatal(err)
	}
	custom, err := e.Categories.Create(ctx, category.Input{Group: "Activités", Name: "Atelier bois", Direction: category.Both})
	if err != nil || custom.System {
		t.Fatalf("custom category %+v %v", custom, err)
	}
	if _, err := e.Categories.Create(ctx, category.Input{Group: "Activités", Name: "Atelier bois", Direction: category.Both}); code(err) != "category_exists" {
		t.Fatalf("duplicate category: %v", err)
	}
	if _, err := e.Categories.Create(ctx, category.Input{Name: "x", Direction: "up"}); code(err) != "validation_failed" {
		t.Fatalf("invalid category: %v", err)
	}
	if err := e.Payments.SetCategory(ctx, got, custom.ID); err != nil {
		t.Fatalf("custom category not usable: %v", err)
	}
}

func TestInstallmentsMatchThroughCounterpartyHistory(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	c := e.Company(t)
	inv := e.Issued(t, c.ID, testenv.Line("Autre", 1, 50000, 2000))
	h := payment.Handler(e.Payments, testenv.Logger())
	for _, r := range []map[string]any{tx("i-1", 20000, "Acompte "+inv.Number), tx("i-2", 20000, "VIR ACME")} {
		if err := h(context.Background(), record(t, payment.EventImported, r)); err != nil {
			t.Fatal(err)
		}
	}
	first, _ := e.Payments.LoadTransaction(ctx, "i-1")
	second, _ := e.Payments.LoadTransaction(ctx, "i-2")
	if len(first.Suggestions) != 1 || first.Suggestions[0].Reason != "number+installment" {
		t.Fatalf("first installment %+v", first.Suggestions)
	}
	if len(second.Suggestions) != 0 {
		t.Fatalf("an unlabelled installment of an unknown payer must not match: %+v", second.Suggestions)
	}
	if _, err := e.Payments.Confirm(ctx, first, nil, ""); err != nil {
		t.Fatal(err)
	}
	third := tx("i-3", 20000, "VIR ACME")
	if err := h(context.Background(), record(t, payment.EventImported, third)); err != nil {
		t.Fatal(err)
	}
	got, _ := e.Payments.LoadTransaction(ctx, "i-3")
	if len(got.Suggestions) != 1 || got.Suggestions[0].ID != inv.ID || got.Suggestions[0].AmountCents != 20000 ||
		got.Suggestions[0].Reason != "installment+customer" || got.Status != payment.TxSuggested {
		t.Fatalf("second installment %+v", got)
	}
	if _, err := e.Payments.Confirm(ctx, got, nil, ""); err != nil {
		t.Fatal(err)
	}
	if after, _ := e.Invoices.Load(ctx, inv.ID); after.Status != invoice.StatusPartiallyPaid || after.PaidCents != 40000 {
		t.Fatalf("invoice %+v", after)
	}
}
