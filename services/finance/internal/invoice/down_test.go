package invoice_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

// TestStoreDown checks that a store outage surfaces as an error instead of a panic.
func TestStoreDown(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	c := e.Company(t)
	draft := e.Draft(t, c.ID, "")
	issued := e.Issued(t, c.ID)
	in := invoice.Input{SiteID: "paris", CustomerID: c.ID, Subject: "S", Lines: []money.Line{testenv.Line("Table", 1, 1000, 2000)}}
	e.Store.Client.Disconnect(ctx) //nolint:errcheck
	var err error
	check := func(name string) {
		t.Helper()
		if err == nil {
			t.Errorf("%s: want error with the store down", name)
		}
	}
	_, err = e.Invoices.Load(ctx, "x")
	check("Load")
	_, err = e.Invoices.List(ctx, invoice.Filter{}, "", 10)
	check("List")
	_, err = e.Invoices.ArchivePending(ctx)
	check("ArchivePending")
	_, _, err = e.Invoices.ApplyPayment(ctx, "x", 100)
	check("ApplyPayment")
	_, err = e.Invoices.Create(ctx, draft)
	check("Create")
	_, err = e.Invoices.Update(ctx, draft, in)
	check("Update")
	_, err = e.Invoices.Issue(ctx, draft)
	check("Issue")
	_, err = e.Invoices.CreditNote(ctx, issued, invoice.CreditInput{Reason: "r", Lines: in.Lines})
	check("CreditNote")
	_, err = e.Invoices.Import(ctx, draft, invoice.Legacy{Number: "F-2024-0001", IssueDate: "2024-01-01"})
	check("Import")
	if e.Invoices.Delete(ctx, draft) == nil {
		t.Error("Delete: want error")
	}
}
