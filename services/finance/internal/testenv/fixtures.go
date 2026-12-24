package testenv

import (
	"testing"

	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
)

// Company creates a company customer.
func (e *Env) Company(t testing.TB) party.Party {
	t.Helper()
	p, err := e.Customers.Create(As(Treasurer), party.Input{Kind: party.KindCompany, Name: "ACME SAS", SIRET: "98765432100018",
		VATNumber: "FR45987654321", Address: party.Address{Line1: "1 avenue des Champs", PostalCode: "75008", City: "Paris"}})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// Supplier creates a company supplier.
func (e *Env) Supplier(t testing.TB, name, siret string) party.Party {
	t.Helper()
	p, err := e.Suppliers.Create(As(Treasurer), party.Input{Kind: party.KindCompany, Name: name, SIRET: siret})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// Individual creates an individual customer (encrypted identity).
func (e *Env) Individual(t testing.TB) party.Party {
	t.Helper()
	p, err := e.Customers.Create(As(Treasurer), party.Input{Kind: party.KindIndividual, Name: "Élodie Martin",
		Emails: []string{"elodie@example.org"}, Address: party.Address{Line1: "3 rue des Lilas", PostalCode: "69001", City: "Lyon"}})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// Line returns a simple line of n units at price cents and rate bp.
func Line(desc string, units int64, cents int64, bp int) money.Line {
	return money.Line{Description: desc, Quantity: units * 1000, UnitPriceCents: cents, VATRateBP: bp}
}

// Draft creates a draft invoice on site paris for a customer.
func (e *Env) Draft(t testing.TB, customerID, projectID string, lines ...money.Line) invoice.Invoice {
	t.Helper()
	if len(lines) == 0 {
		lines = []money.Line{Line("Découpe laser", 2, 4500, 2000), Line("Livre", 1, 3200, 550)}
	}
	ctx := As(Treasurer)
	inv, err := e.Invoices.Prepare(ctx, invoice.Input{SiteID: "paris", ProjectID: projectID, CustomerID: customerID,
		Subject: "Prestations", Lines: lines})
	if err != nil {
		t.Fatal(err)
	}
	if inv, err = e.Invoices.Create(ctx, inv); err != nil {
		t.Fatal(err)
	}
	return inv
}

// Issued creates and issues an invoice.
func (e *Env) Issued(t testing.TB, customerID string, lines ...money.Line) invoice.Invoice {
	t.Helper()
	inv, err := e.Invoices.Issue(As(Treasurer), e.Draft(t, customerID, "", lines...))
	if err != nil {
		t.Fatal(err)
	}
	return inv
}
