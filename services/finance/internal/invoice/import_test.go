package invoice_test

import (
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/ledger"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func prepare(t *testing.T, e *testenv.Env, customerID string) invoice.Invoice {
	t.Helper()
	inv, err := e.Invoices.Prepare(testenv.As(testenv.Treasurer), invoice.Input{SiteID: "paris", CustomerID: customerID,
		Subject: "Prestations", Notes: "Imported from Abby migration",
		Lines: []money.Line{testenv.Line("Découpe laser", 2, 4500, 2000), testenv.Line("Livre", 1, 3200, 550)}})
	if err != nil {
		t.Fatal(err)
	}
	return inv
}

func TestImportKeepsLegacyIdentity(t *testing.T) {
	e := testenv.New(t)
	c := e.Company(t)
	ctx := testenv.As(testenv.Treasurer)
	out, err := e.Invoices.Import(ctx, prepare(t, e, c.ID), invoice.Legacy{Number: "F-2024-0003", IssueDate: "2024-03-05"})
	if err != nil {
		t.Fatal(err)
	}
	if out.Number != "F-2024-0003" || out.IssueDate != "2024-03-05" || out.DueDate != "2024-04-04" ||
		out.Status != invoice.StatusIssued || !out.Imported {
		t.Fatalf("imported %+v", out)
	}
	stored, err := e.Invoices.Load(ctx, out.ID)
	if err != nil || stored.Number != "F-2024-0003" || stored.Buyer == nil || stored.Buyer.Name != "ACME SAS" {
		t.Fatalf("stored %+v %v", stored, err)
	}
	if out.PDF == nil || out.PDF.State != invoice.PDFReady || out.PDF.PlatformState != "" || e.Files.Count() != 1 {
		t.Fatalf("pdf %+v", out.PDF)
	}
	entries, _ := store.Find[ledger.Entry](t.Context(), e.Store.Journal, bson.D{})
	if len(entries) != 1 || !entries[0].Balanced() || entries[0].Date != "2024-03-05" || entries[0].FiscalYear != 2024 ||
		entries[0].PieceRef != "F-2024-0003" || entries[0].Lines[0].DebitCents != 14176 {
		t.Fatalf("journal %+v", entries)
	}
	if len(e.Audits(t, "finance.invoice.import")) != 1 || len(e.Published(t, "finance.invoice.v1", invoice.EventIssued)) != 1 {
		t.Fatal("import not audited/published")
	}
	// The gap-free sequences of the current year are untouched.
	next, err := e.Invoices.Issue(ctx, e.Draft(t, c.ID, ""))
	if err != nil || next.Number != "F-PARIS-2026-0001" {
		t.Fatalf("next number: %v %s", err, next.Number)
	}
}

func TestImportChecks(t *testing.T) {
	e := testenv.New(t)
	c := e.Company(t)
	ctx := testenv.As(testenv.Treasurer)
	if _, err := e.Invoices.Import(ctx, prepare(t, e, c.ID), invoice.Legacy{Number: "F-2024-0003", IssueDate: "2024-03-05", DueDate: "2024-03-20"}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Invoices.Import(ctx, prepare(t, e, c.ID), invoice.Legacy{Number: "F-2024-0003", IssueDate: "2024-03-06"}); code(err) != "number_taken" {
		t.Fatalf("duplicate: %v", err)
	}
	for _, leg := range []invoice.Legacy{
		{Number: "F-PARIS-2026-0001", IssueDate: "2024-03-05"},
		{Number: "F-2024-0004", IssueDate: "05/03/2024"},
		{Number: "F-2024-0004", IssueDate: "2024-03-05", DueDate: "soon"},
	} {
		if _, err := e.Invoices.Import(ctx, prepare(t, e, c.ID), leg); code(err) != "validation_failed" {
			t.Fatalf("%+v: %v", leg, err)
		}
	}
	if _, err := e.Invoices.Import(ctx, prepare(t, e, ""), invoice.Legacy{Number: "F-2024-0004", IssueDate: "2024-03-05"}); code(err) != "validation_failed" {
		t.Fatalf("no customer: %v", err)
	}
}
