package invoice_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func customer(t *testing.T, e *testenv.Env, in party.Input) party.Party {
	t.Helper()
	in.Name, in.Address.Line1, in.Address.PostalCode, in.Address.City = "Client", "1 rue A", "75001", "Ville"
	p, err := e.Customers.Create(testenv.As(testenv.Treasurer), in)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestRegimes issues an invoice at 0 % to each kind of customer and reads its Factur-X data.
func TestRegimes(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	for name, c := range map[string]struct {
		party            party.Input
		category, regime string
		state            string
		want             []string
	}{
		"company": {party.Input{Kind: party.KindCompany, SIREN: "987654321", ElectronicAddress: "987654321_ACHATS"}, "goods", invoice.RegimeB2B, invoice.TransmissionPending,
			[]string{">B1<", "BAR", "<ram:Content>B2B<", `schemeID="0225">987654321_ACHATS<`, "<ram:CategoryCode>E<"}},
		"individual": {party.Input{Kind: party.KindIndividual, Emails: []string{"a@example.org"}}, "services", invoice.RegimeB2C, invoice.TransmissionPending,
			[]string{">S1<", "<ram:Content>B2C<", `schemeID="EM">a@example.org<`}},
		"public body": {party.Input{Kind: party.KindAdministration, SIREN: "987654321"}, "mixed", invoice.RegimeB2G, invoice.TransmissionManual, []string{">M1<"}},
		"EU services": {party.Input{Kind: party.KindCompany, VATNumber: "DE123456789", Address: party.Address{Country: "DE"}}, "services", invoice.RegimeB2BInt, invoice.TransmissionPending,
			[]string{"<ram:Content>B2BINT<", "<ram:CategoryCode>AE<", "VATEX-EU-AE"}},
		"EU goods": {party.Input{Kind: party.KindCompany, VATNumber: "DE123456789", Address: party.Address{Country: "DE"}}, "goods", invoice.RegimeB2BInt, invoice.TransmissionPending,
			[]string{"<ram:CategoryCode>K<", "VATEX-EU-IC", "ShipToTradeParty"}},
		"export": {party.Input{Kind: party.KindCompany, Address: party.Address{Country: "CH"}}, "goods", invoice.RegimeB2BInt, invoice.TransmissionPending,
			[]string{"<ram:CategoryCode>G<", "VATEX-EU-G"}},
	} {
		t.Run(name, func(t *testing.T) {
			inv, err := e.Invoices.Prepare(ctx, invoice.Input{SiteID: "paris", CustomerID: customer(t, e, c.party).ID, OperationCategory: c.category,
				VATExemptionReason: "Exonération", Lines: []money.Line{testenv.Line("a", 1, 100, 0)}})
			if err == nil {
				inv, err = e.Invoices.Create(ctx, inv)
			}
			if err == nil {
				inv, err = e.Invoices.Issue(ctx, inv)
			}
			if err != nil || inv.Regime != c.regime || inv.Transmission.State != c.state {
				t.Fatalf("%s %+v %v", inv.Regime, inv.Transmission, err)
			}
			x, err := e.Invoices.XML(ctx, inv)
			if err != nil {
				t.Fatal(err)
			}
			for _, w := range c.want {
				if !strings.Contains(string(x), w) {
					t.Errorf("missing %s", w)
				}
			}
			if inv.ReportsPayments() != (c.category == "services") {
				t.Error("payments to declare")
			}
		})
	}
}

func codes(r invoice.Report, severity string) []string {
	out := []string{}
	for _, c := range r.Checks {
		if c.Severity == severity {
			out = append(out, c.Code)
		}
	}
	slices.Sort(out)
	return out
}

func expectChecks(t *testing.T, e *testenv.Env, inv invoice.Invoice, errs, warnings string) invoice.Report {
	t.Helper()
	r, err := e.Invoices.Check(testenv.As(testenv.Treasurer), inv)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(codes(r, invoice.SeverityError), " "); got != errs {
		t.Errorf("errors %q, want %q", got, errs)
	}
	if got := strings.Join(codes(r, invoice.SeverityWarning), " "); got != warnings {
		t.Errorf("warnings %q, want %q", got, warnings)
	}
	return r
}

func TestChecks(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	company := e.Company(t)
	e.Platform.Directory = map[string]bool{"987654321": true}
	if r := expectChecks(t, e, e.Draft(t, company.ID, ""), "", ""); !r.Platform || r.Regime != invoice.RegimeB2B {
		t.Errorf("%+v", r)
	}
	e.Platform.Directory = nil
	expectChecks(t, e, e.Draft(t, company.ID, ""), "", "buyer_not_listed")
	e.Platform.Err = errors.New("down") // the directory never blocks
	expectChecks(t, e, e.Draft(t, company.ID, ""), "", "")
	e.Platform.Err = nil
	empty := e.Draft(t, "", "")
	empty.Lines, empty.Totals = nil, money.Totals{}
	expectChecks(t, e, empty, "customer lines", "")
	expectChecks(t, e, e.Draft(t, company.ID, "", testenv.Line("a", 1, 100, 0)), "vat_exemption_reason", "buyer_not_listed")

	bare, err := e.Customers.Create(ctx, party.Input{Kind: party.KindCompany, Name: "Bare"})
	if err != nil {
		t.Fatal(err)
	}
	draft := e.Draft(t, bare.ID, "")
	expectChecks(t, e, draft, "buyer_siren", "buyer_address buyer_vat_number")
	if _, err := e.Invoices.Issue(ctx, draft); code(err) != "validation_failed" {
		t.Errorf("issued without the SIREN of its buyer: %v", err)
	}
	person := e.Draft(t, e.Individual(t).ID, "")
	person.OperationCategory = "mixed"
	expectChecks(t, e, person, "mixed_consumer", "")
	e.EInvoicing.Client = nil
	expectChecks(t, e, draft, "", "buyer_address buyer_siren buyer_vat_number")
	town := customer(t, e, party.Input{Kind: party.KindAdministration, SIREN: "987654321"})
	expectChecks(t, e, e.Draft(t, town.ID, ""), "", "public_body")
	if err := e.Customers.Delete(ctx, bare); err != nil {
		t.Fatal(err)
	}
	expectChecks(t, e, draft, "customer", "")

	if _, err := e.Settings.Put(testenv.Service(), settings.Settings{PaymentTermsDays: 30}); err != nil {
		t.Fatal(err)
	}
	e.Org.Org.SIRET, e.Org.Org.Address = "123", "quelque part"
	expectChecks(t, e, e.Draft(t, company.ID, ""), "seller_siret_format seller_vat_number", "seller_address_format seller_iban")
	e.Org.Err = errors.New("down")
	if _, err := e.Invoices.Check(ctx, draft); err == nil {
		t.Error("organisation unavailable")
	}
}

// TestFranchise: without VAT number, only invoices without VAT may be issued.
func TestFranchise(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	if _, err := e.Settings.Put(testenv.Service(), settings.Settings{PaymentTermsDays: 30}); err != nil {
		t.Fatal(err)
	}
	id := e.Company(t).ID
	if _, err := e.Invoices.Issue(ctx, e.Draft(t, id, "")); code(err) != "seller_incomplete" {
		t.Errorf("VAT charged without number: %v", err)
	}
	inv := e.Draft(t, id, "", testenv.Line("a", 1, 100, 0))
	inv.VATExemptionReason = "TVA non applicable, art. 293 B du CGI"
	inv, err := e.Invoices.Update(ctx, inv, invoice.Input{SiteID: "paris", CustomerID: id, VATExemptionReason: inv.VATExemptionReason, Lines: inv.Lines})
	if err == nil {
		inv, err = e.Invoices.Issue(ctx, inv)
	}
	if err != nil {
		t.Fatal(err)
	}
	if x, err := e.Invoices.XML(ctx, inv); err != nil || !strings.Contains(string(x), "VATEX-FR-FRANCHISE") || !strings.Contains(string(x), `schemeID="FC">123456789<`) {
		t.Errorf("%s %v", x, err)
	}
}

func TestDropSignatures(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Service()
	inv := e.Issued(t, e.Company(t).ID)
	if _, err := e.Store.Invoices.UpdateOne(ctx, mongox.ByID(inv.ID), bson.D{{Key: "$set", Value: bson.D{
		{Key: "signing", Value: bson.D{{Key: "envelope_id", Value: ids.New()}}}}}}); err != nil {
		t.Fatal(err)
	}
	drop := func(context.Context, string) error { return errors.New("down") }
	for _, want := range []int{1, 0} {
		if n, err := e.Invoices.DropSignatures(ctx, drop); err != nil || n != want {
			t.Errorf("dropped %d, want %d: %v", n, want, err)
		}
	}
}
