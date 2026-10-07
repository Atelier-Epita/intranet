package doc_test

import (
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
)

func TestParty(t *testing.T) {
	cases := []struct {
		p     doc.Party
		siren string
		lines []string
	}{
		{doc.Party{SIREN: "123456789", Line1: "1 rue", PostalCode: "75001", City: "Paris"}, "123456789", []string{"1 rue", "75001 Paris"}},
		{doc.Party{SIRET: "98765432100018", City: "Lyon", Country: "FR"}, "987654321", []string{"Lyon"}},
		{doc.Party{SIRET: "123", PostalCode: "1000", Line2: "Bât. B", Country: "BE"}, "", []string{"Bât. B", "1000", "BE"}},
	}
	for _, c := range cases {
		if got := c.p.SIRENOrSIRET(); got != c.siren {
			t.Errorf("siren %q, want %q", got, c.siren)
		}
		if got := c.p.AddressLines(); !slices.Equal(got, c.lines) {
			t.Errorf("lines %v, want %v", got, c.lines)
		}
	}
}

func TestSample(t *testing.T) {
	d := doc.Sample()
	if d.Number == "" || len(d.Lines) == 0 || d.DueCents() != d.Totals.GrossCents-d.PaidCents {
		t.Fatalf("sample %+v", d)
	}
}
