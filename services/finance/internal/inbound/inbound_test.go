package inbound_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/finance/internal/facturx"
	"github.com/Atelier-Epita/intranet/services/finance/internal/inbound"
	"github.com/Atelier-Epita/intranet/services/finance/internal/pdf"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func TestCII(t *testing.T) {
	x, d := testenv.SupplierCII("S1"), testenv.Document()
	base, err := pdf.Render(d)
	if err != nil {
		t.Fatal(err)
	}
	file, err := facturx.Embed(base, x, facturx.Meta{Title: "S1", Date: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{"cii": x, "factur-x": file} {
		inv, err := inbound.Parse(data)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		s := inv.Seller
		if inv.Number != "S1" || inv.TypeCode != "380" || inv.CreditNote() || inv.IssueDate != "2026-10-07" || inv.DueDate != "2026-11-06" ||
			inv.Currency != "EUR" || inv.IBAN != d.IBAN || inv.NetCents != d.Totals.NetCents || inv.VATCents != d.Totals.VATCents || inv.GrossCents != d.Totals.GrossCents {
			t.Errorf("%s: %+v", name, inv)
		}
		if s.Name != "ACME & Fils <SAS>" || s.SIREN != "987654321" || s.VATNumber != "FR45987654321" || s.Country != "FR" || s.DirectoryAddress() != "987654321" {
			t.Errorf("%s: seller %+v", name, s)
		}
		if len(inv.Lines) != len(d.Lines) || inv.Lines[0].Quantity != "2.5" || inv.Lines[0].NetCents != 11250 || inv.Lines[0].VATRate != "20.00" {
			t.Errorf("%s: lines %+v", name, inv.Lines)
		}
	}
}

func TestUBL(t *testing.T) {
	for _, credit := range []bool{false, true} {
		inv, err := inbound.Parse(testenv.SupplierUBL("U1", credit))
		if err != nil {
			t.Fatal(err)
		}
		if inv.Number != "U1" || inv.CreditNote() != credit || inv.DueDate != "2026-10-31" || inv.PrecedingNumber != "F0" || inv.Seller.Name != "Bois SARL" ||
			inv.Seller.DirectoryAddress() != "987654321_X" || inv.Seller.VATNumber != "FR45987654321" || inv.VATCents != 2001 || inv.GrossCents != 12001 ||
			len(inv.Lines) != 1 || inv.Lines[0].Quantity != "2" || inv.Lines[0].NetCents != 10000 {
			t.Errorf("credit %v: %+v", credit, inv)
		}
	}
}

func TestUnreadable(t *testing.T) {
	long := strings.Replace(string(testenv.SupplierCII("S1")), "S1", strings.Repeat("é", 600), 1)
	if inv, err := inbound.Parse([]byte(long)); err != nil || len([]rune(inv.Number)) != 501 {
		t.Errorf("long number: %d %v", len([]rune(inv.Number)), err)
	}
	broken := string(testenv.SupplierUBL("U1", false))
	for name, s := range map[string]string{"empty": "", "text": "bonjour", "pdf": "%PDF-1.7", "other": "<html/>", "no number": strings.Replace(broken, "U1", "", 1),
		"no date": strings.Replace(broken, "2026-10-01", "hier", 1), "cut": broken[:len(broken)-20]} {
		if _, err := inbound.Parse([]byte(s)); !errors.Is(err, inbound.ErrUnreadable) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, amount := range []string{"1e99", "abc", strings.Repeat("9", 30), "1/3"} {
		inv, err := inbound.Parse([]byte(strings.ReplaceAll(broken, "120.01", amount)))
		if err != nil || inv.GrossCents != 0 {
			t.Errorf("%s: %d %v", amount, inv.GrossCents, err)
		}
	}
}
