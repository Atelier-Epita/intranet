package category_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/services/finance/internal/category"
)

func TestDefaultsAreConsistent(t *testing.T) {
	seen := map[string]bool{}
	for _, d := range category.Defaults {
		if d.ID == "" || d.Name == "" || d.Group == "" || seen[d.ID] {
			t.Fatalf("invalid or duplicate default %+v", d)
		}
		if d.Direction != category.Debit && d.Direction != category.Credit && d.Direction != category.Both {
			t.Fatalf("%s: direction %q", d.ID, d.Direction)
		}
		for _, k := range d.Keywords {
			if category.Normalize(k) == "" {
				t.Fatalf("%s: empty keyword %q", d.ID, k)
			}
		}
		seen[d.ID] = true
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		counterparty, remittance string
		incoming                 bool
		want                     string
	}{
		{"URSSAF ILE DE FRANCE", "Prélèvement cotisations", false, "cotisation-urssaf"},
		{"LCL", "FRAIS TENUE DE COMPTE T3", false, "frais-bancaires"},
		{"SNCF", "Billet Paris Lyon", false, "frais-deplacement"},
		{"DUPONT Jean", "Cotisation adhérent 2026", true, "cotisations-adherents"},
		{"Ville de Paris", "Subvention fonctionnement", true, "subvention-exploitation"},
		{"Agence Pôle Emploi", "", false, "cotisation-pole-emploi"},
	}
	for _, c := range cases {
		got := category.Classify(c.counterparty, c.remittance, c.incoming)
		if len(got) == 0 || got[0].ID != c.want {
			t.Errorf("%s / %s: got %+v, want %s first", c.counterparty, c.remittance, got, c.want)
		}
	}
}

func TestClassifyRespectsDirectionAndWords(t *testing.T) {
	for _, sg := range category.Classify("URSSAF", "cotisations", true) {
		if sg.ID == "cotisation-urssaf" {
			t.Fatalf("debit category suggested for an incoming amount: %+v", sg)
		}
	}
	if got := category.Classify("ACTIVA SARL", "", false); len(got) != 0 {
		t.Fatalf("keyword matched inside a word: %+v", got)
	}
	if got := category.Classify("Inconnu", "???", false); len(got) != 0 {
		t.Fatalf("unrelated text classified: %+v", got)
	}
}
