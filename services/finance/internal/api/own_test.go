package api

import (
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

// TestMyCustomers: members read the customer records linked to them, decrypted, without any permission.
func TestMyCustomers(t *testing.T) {
	x := newHarness(t)
	ctx := testenv.As(treasurer)
	add := func(kind, name, user string) party.Party {
		p, err := x.env.Customers.Create(ctx, party.Input{Kind: kind, Name: name, UserID: user, Phone: "0102030405", Notes: "SECRET",
			Emails: []string{"contact@example.org"}, Address: party.Address{Line1: "3 rue des Lilas", City: "Lyon"}})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	add(party.KindIndividual, "Élodie Martin", member)
	add(party.KindCompany, "ACME", member)
	add(party.KindIndividual, "Jean Autre", stranger)
	add(party.KindIndividual, "Sans Compte", "")
	if err := x.env.Customers.Delete(ctx, add(party.KindIndividual, "Ancienne Fiche", member)); err != nil {
		t.Fatal(err)
	}

	got := x.Own("/v1/finance/me/customers", member)
	if len(got) != 3 {
		t.Fatalf("customers %s", got)
	}
	for i, want := range [][]string{{"Élodie Martin", "3 rue des Lilas", "0102030405", "contact@example.org"}, {"ACME"}, {"Ancienne Fiche", "deleted_at"}} {
		for _, s := range append(want, `"has_notes":true`) {
			if !strings.Contains(string(got[i]), s) {
				t.Errorf("no %s in %s", s, got[i])
			}
		}
		for _, hidden := range []string{"SECRET", treasurer, "account_code", "user_id"} {
			if strings.Contains(string(got[i]), hidden) {
				t.Errorf("%s in %s", hidden, got[i])
			}
		}
	}
	if s := string(got[1]); strings.Contains(s, "contact@") || strings.Contains(s, "0102030405") {
		t.Errorf("contact of an organisation: %s", s)
	}
	if got := x.Own("/v1/finance/me/customers", treasurer); len(got) != 0 {
		t.Errorf("the treasurer has no record of their own: %s", got)
	}
}
