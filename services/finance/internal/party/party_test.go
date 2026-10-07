package party_test

import (
	"bytes"
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func TestValidation(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	terms := 90
	cases := map[string]party.Input{
		"kind":               {Kind: "x", Name: "A"},
		"name":               {Kind: party.KindCompany},
		"siren":              {Kind: party.KindCompany, Name: "A", SIREN: "12"},
		"siret":              {Kind: party.KindCompany, Name: "A", SIRET: "1234"},
		"vat_number":         {Kind: party.KindCompany, Name: "A", VATNumber: "12"},
		"address.country":    {Kind: party.KindCompany, Name: "A", Address: party.Address{Country: "FRA"}},
		"emails":             {Kind: party.KindCompany, Name: "A", Emails: []string{"nope"}},
		"phone":              {Kind: party.KindCompany, Name: "A", Phone: "abc"},
		"user_id":            {Kind: party.KindCompany, Name: "A", UserID: "x"},
		"payment_terms_days": {Kind: party.KindCompany, Name: "A", PaymentTermsDays: &terms},
	}
	for field, in := range cases {
		_, err := e.Customers.Create(ctx, in)
		if problem.From(err).Fields[field] == "" {
			t.Errorf("%s: %v", field, err)
		}
	}
	if _, err := e.Suppliers.Create(ctx, party.Input{Kind: party.KindCompany, Name: "S", UserID: testenv.Member}); problem.From(err).Fields["user_id"] == "" {
		t.Error("suppliers cannot be linked to users")
	}
}

func TestCompanyLifecycle(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	p, err := e.Customers.Create(ctx, party.Input{Kind: party.KindCompany, Name: " Bois & Co ", SIRET: "123 456 789 00012",
		VATNumber: "fr 12 123456789", Emails: []string{"compta@bois.example"}, UserID: testenv.Member})
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Bois & Co" || p.SIREN != "123456789" || p.VATNumber != "FR12123456789" || p.Address.Country != "FR" || p.AccountCode[0] != 'C' {
		t.Fatalf("normalised %+v", p)
	}
	p, err = e.Customers.Update(ctx, p, party.Input{Kind: party.KindAdministration, Name: "Mairie"})
	if err != nil || p.Version != 2 || !p.Professional() {
		t.Fatalf("update %v %+v", err, p)
	}
	found, err := e.Customers.List(ctx, party.Filter{Query: "mair"}, "", 10)
	if err != nil || len(found) != 1 {
		t.Fatalf("search %v %d", err, len(found))
	}
	if err := e.Customers.Delete(ctx, p); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Customers.Load(ctx, p.ID); problem.From(err).Code != "customer_not_found" {
		t.Fatalf("deleted: %v", err)
	}
	if _, err := e.Customers.Load(ctx, "bad"); problem.From(err).Code != "customer_not_found" {
		t.Fatal("invalid id")
	}
	stale := p
	stale.Version = 1
	if _, err := e.Customers.Update(ctx, stale, party.Input{Kind: party.KindCompany, Name: "X"}); problem.From(err).Code != "concurrent_modification" {
		t.Fatalf("stale: %v", err)
	}
	if len(e.Published(t, "finance.customer.v1", "finance.customer.created")) != 1 || len(e.Audits(t, "finance.customer.delete")) != 1 {
		t.Fatal("events/audit")
	}
}

func TestIndividualEncrypted(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	p := e.Individual(t)
	if p.Name != "Élodie Martin" || p.Emails[0] != "elodie@example.org" {
		t.Fatalf("decrypted view %+v", p)
	}
	raw, err := e.Store.Customers.FindOne(context.Background(), bson.D{{Key: "_id", Value: p.ID}}).Raw()
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("Martin")) || bytes.Contains(raw, []byte("elodie")) || bytes.Contains(raw, []byte("Lilas")) {
		t.Fatal("identity stored in clear")
	}
	for _, m := range e.RawOutbox(t) {
		if bytes.Contains(m, []byte("Martin")) {
			t.Fatal("identity published in clear")
		}
	}
	list, err := e.Customers.List(ctx, party.Filter{Query: "elod", Kind: party.KindIndividual}, "", 10)
	if err != nil || len(list) != 1 || list[0].Name != "Élodie Martin" {
		t.Fatalf("blind index search %v %+v", err, list)
	}
	if l, _ := e.Customers.List(ctx, party.Filter{UserID: testenv.Member}, "", 10); len(l) != 0 {
		t.Fatal("user filter")
	}
	if a := (party.Address{Line1: "1 rue", PostalCode: "1000", City: "Bruxelles", Country: "BE"}).Lines(); len(a) != 3 || a[2] != "BE" {
		t.Fatalf("lines %v", a)
	}
}
