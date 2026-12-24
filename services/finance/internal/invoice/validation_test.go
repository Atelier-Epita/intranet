//go:build validation

package invoice_test

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/layout"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

// TestFacturXValidation issues representative invoices through the service, renders their
// Factur-X PDF and validates each one in Docker with veraPDF (PDF/A-3B) and the Mustang CLI
// (Factur-X EN 16931: XSD and Schematron). Run it with `make validate-facturx` (Docker
// required); FACTURX_OUT keeps the generated files in a directory and FACTURX_STRICT=1 also
// fails on Schematron warnings.
func TestFacturXValidation(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	issue := func(customer string, in invoice.Input) invoice.Invoice {
		t.Helper()
		in.SiteID, in.CustomerID = "paris", customer
		inv, err := e.Invoices.Prepare(ctx, in)
		if err == nil {
			inv, err = e.Invoices.Create(ctx, inv)
		}
		if err == nil {
			inv, err = e.Invoices.Issue(ctx, inv)
		}
		if err != nil {
			t.Fatal(err)
		}
		return inv
	}
	company := e.Company(t)
	foreign, err := e.Customers.Create(ctx, party.Input{Kind: party.KindCompany, Name: "Maker GmbH", VATNumber: "DE123456789",
		Emails: []string{"buchhaltung@maker.example"}, Address: party.Address{Line1: "Hauptstraße 5", PostalCode: "10115", City: "Berlin", Country: "DE"}})
	if err != nil {
		t.Fatal(err)
	}
	standard := issue(company.ID, invoice.Input{Subject: "Découpe laser", ServiceDate: "2026-10-01", OperationCategory: "services",
		Lines: []money.Line{testenv.Line("Découpe laser contreplaqué", 2, 4500, 2000)}})
	credit, err := e.Invoices.CreditNote(ctx, standard, invoice.CreditInput{Reason: "Geste commercial",
		Lines: []money.Line{testenv.Line("Remise geste commercial", 1, 2000, 2000)}})
	if err == nil {
		credit, err = e.Invoices.Issue(ctx, credit)
	}
	if err != nil {
		t.Fatal(err)
	}
	samples := map[string]invoice.Invoice{
		"standard":    standard,
		"credit-note": credit,
		"multi-rate": issue(company.ID, invoice.Input{Subject: "Fournitures et formation", OperationCategory: "mixed",
			VATExemptionReason: "Exonération article 261-4-4° du CGI", Notes: "Merci pour votre confiance.",
			Lines: []money.Line{
				{Description: "Plaque PMMA 600×400", Quantity: 3000, Unit: "piece", UnitPriceCents: 1890, VATRateBP: 2000, DiscountBP: 1000},
				{Description: "Découpe", Quantity: 2500, Unit: "h", UnitPriceCents: 4500, VATRateBP: 1000},
				{Description: "Livre technique", Quantity: 1000, UnitPriceCents: 3200, VATRateBP: 550},
				{Description: "Revue", Quantity: 2000, UnitPriceCents: 650, VATRateBP: 210},
				{Description: "Formation (exonérée)", Quantity: 1000, UnitPriceCents: 15000, VATRateBP: 0},
			}}),
		"b2c": issue(e.Individual(t).ID, invoice.Input{Subject: "Impression 3D", OperationCategory: "goods",
			Lines: []money.Line{testenv.Line("Impression 3D PLA", 3, 1250, 2000)}}),
		"tree": issue(company.ID, invoice.Input{Subject: "Sweats du club", OperationCategory: "mixed", Lines: e.TreeLines(3)}),
		"summary": issue(company.ID, invoice.Input{Subject: "Sweats du club", OperationCategory: "mixed", Lines: e.TreeLines(30),
			Print: &layout.Print{Options: layout.OptionsSummary, Personalization: true, Images: true}}),
		"eu-b2b": issue(foreign.ID, invoice.Input{Subject: "Prestation atelier", ServiceDate: "2026-10-02", OperationCategory: "services",
			Lines: []money.Line{testenv.Line("Fraisage CNC", 4, 6000, 2000)}}),
	}
	exempt := func(customer, category string) invoice.Invoice {
		return issue(customer, invoice.Input{Subject: "Hors taxes", ServiceDate: "2026-10-02", OperationCategory: category,
			VATExemptionReason: "Exonération de TVA", Lines: []money.Line{testenv.Line("Pièce", 2, 5000, 0)}})
	}
	samples["eu-services"], samples["eu-goods"] = exempt(foreign.ID, "services"), exempt(foreign.ID, "goods")
	swiss, err := e.Customers.Create(ctx, party.Input{Kind: party.KindCompany, Name: "Maker AG", Emails: []string{"info@maker.example"},
		Address: party.Address{Line1: "Bahnhofstrasse 1", PostalCode: "8001", City: "Zürich", Country: "CH"}})
	if err != nil {
		t.Fatal(err)
	}
	samples["export"] = exempt(swiss.ID, "goods")
	cfg, err := e.Settings.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cfg.VATNumber = "" // franchise en base
	if _, err := e.Settings.Put(testenv.Service(), cfg); err != nil {
		t.Fatal(err)
	}
	samples["franchise"] = exempt(company.ID, "services")
	dir := os.Getenv("FACTURX_OUT")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // read by the validator containers
		t.Fatal(err)
	}
	_ = os.Chmod(dir, 0o755) //nolint:gosec // read by the validator containers
	for name, inv := range samples {
		pdf, xml, err := e.Invoices.FacturX(ctx, inv)
		if err != nil {
			t.Fatal(err)
		}
		for ext, b := range map[string][]byte{".pdf": pdf, ".xml": xml} {
			if err := os.WriteFile(filepath.Join(dir, name+ext), b, 0o644); err != nil { //nolint:gosec // read by the containers
				t.Fatal(err)
			}
		}
	}
	strict := os.Getenv("FACTURX_STRICT") == "1"
	for _, name := range slices.Sorted(maps.Keys(samples)) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			vp, mu := veraPDF(t, dir, name+".pdf"), mustang(t, dir, name+".pdf")
			t.Logf("veraPDF PDF/A-3B: %s; Mustang Factur-X: %s", vp, mu)
			for _, w := range mu.Warnings {
				t.Logf("warning: %s", w)
			}
			for _, e := range append(vp.Errors, mu.Errors...) {
				t.Errorf("error: %s", e)
			}
			if !vp.OK || !mu.OK || strict && len(mu.Warnings) > 0 {
				t.Fail()
			}
		})
	}
}
