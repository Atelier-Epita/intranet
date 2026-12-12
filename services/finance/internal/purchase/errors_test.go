package purchase_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/purchase"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func TestPurchaseRejections(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	cfg := settings.Defaults()
	if _, _, err := e.Purchases.Settle(ctx, cfg, "missing", "paris", 1, false); problem.From(err).Status != 404 {
		t.Fatalf("settle unknown: %v", err)
	}
	if _, err := e.Purchases.Load(ctx, "missing"); problem.From(err).Status != 404 {
		t.Fatalf("load unknown: %v", err)
	}
	if _, err := e.Purchases.Prepare(ctx, purchase.Input{}); problem.From(err).Code != "validation_failed" {
		t.Fatalf("prepare empty: %v", err)
	}
	p := purchase.Purchase{Status: purchase.StatusRefused}
	if _, err := e.Purchases.Update(ctx, p, purchase.Input{}); err == nil {
		t.Fatal("update invalid")
	}
	if _, err := e.Purchases.Move(ctx, p, purchase.StatusOrdered, purchase.Decision{}); problem.From(err).Code != "invalid_transition" {
		t.Fatalf("move: %v", err)
	}
	if _, err := e.Purchases.AttachInvoice(ctx, purchase.Purchase{}, purchase.InvoiceInput{FileID: "bad"}); problem.From(err).Code != "validation_failed" {
		t.Fatalf("attach: %v", err)
	}
}
