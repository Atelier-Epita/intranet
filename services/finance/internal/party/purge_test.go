package party_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

// TestPurgeDeleted: a deleted individual is erased at once without accounting document, otherwise after the retention
// period; issued invoices keep their archived PDF.
func TestPurgeDeleted(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	kept, gone, invoiced := e.Individual(t), e.Individual(t), e.Individual(t)
	company := e.Company(t)
	inv := e.Issued(t, invoiced.ID)
	pdf, err := e.Invoices.PDF(ctx, inv)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []party.Party{gone, invoiced, company} {
		if err := e.Customers.Delete(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	purge := func(want int) {
		t.Helper()
		if n, err := e.Customers.PurgeDeleted(testenv.Service()); err != nil || n != want {
			t.Fatalf("erased %d %v, want %d", n, err, want)
		}
	}
	purge(1)
	purge(0)
	var raw bson.M
	if err := e.Store.Customers.FindOne(context.Background(), bson.D{{Key: "_id", Value: gone.ID}}).Decode(&raw); err != nil {
		t.Fatal(err)
	}
	if raw["name"] != "" || len(raw["emails"].(bson.A)) != 0 || len(raw["search_terms"].(bson.A)) != 0 || raw["phone"] != nil || raw["notes"] != nil {
		t.Fatalf("left after the erasure: %v", raw)
	}
	if n, _ := e.DB.Collection("data_keys").CountDocuments(context.Background(), bson.D{{Key: "_id", Value: gone.ID}}); n != 0 {
		t.Fatal("the key is kept")
	}
	if len(e.Audits(t, "finance.customer.erase")) != 1 {
		t.Fatal("erasure not audited")
	}
	if _, err := e.Customers.Load(ctx, kept.ID); err != nil {
		t.Fatalf("live customer: %v", err)
	}

	e.Clock.Set(time.Date(2036, 12, 31, 12, 0, 0, 0, time.UTC)) // the fiscal year 2026 ended on 2026-12-31
	purge(0)
	e.Clock.Set(time.Date(2037, 1, 2, 0, 0, 0, 0, time.UTC))
	purge(1)
	inv, err = e.Invoices.Load(ctx, inv.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := e.Invoices.PDF(ctx, inv); err != nil || !bytes.Equal(got, pdf) {
		t.Fatalf("archived PDF: %v", err)
	}
	if x, err := e.Invoices.XML(ctx, inv); err != nil || len(x) == 0 {
		t.Fatalf("XML of the archived PDF: %v", err)
	}
	inv.PDF = nil // without the archive, nothing can be rendered again
	if _, err := e.Invoices.XML(ctx, inv); problem.From(err).Code != "customer_erased" {
		t.Fatalf("XML: %v", err)
	}
	if _, err := e.Invoices.PDF(ctx, inv); err == nil {
		t.Fatal("PDF of an erased customer rendered without its archive")
	}
}

// TestIndividualNotesSealed: the notes on individuals are sealed, older clear ones stay readable until they are.
func TestIndividualNotesSealed(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	p := e.Individual(t)
	stored := func() string {
		var raw struct {
			Notes string `bson:"notes"`
		}
		if err := e.Store.Customers.FindOne(context.Background(), bson.D{{Key: "_id", Value: p.ID}}).Decode(&raw); err != nil {
			t.Fatal(err)
		}
		return raw.Notes
	}
	in := party.Input{Kind: party.KindIndividual, Name: "Élodie Martin", Notes: "Rappeler le soir"}
	p, err := e.Customers.Update(ctx, p, in)
	if err != nil || p.Notes != in.Notes || stored() == in.Notes || stored() == "" {
		t.Fatalf("sealed %q %v", stored(), err)
	}
	if _, err := e.Store.Customers.UpdateOne(context.Background(), bson.D{{Key: "_id", Value: p.ID}}, bson.D{{Key: "$set", Value: bson.D{{Key: "notes", Value: in.Notes}}}}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []int{1, 0} {
		if got, err := e.Customers.Load(ctx, p.ID); err != nil || got.Notes != in.Notes {
			t.Fatalf("read %q %v", got.Notes, err)
		}
		if n, err := e.Customers.SealNotes(ctx); err != nil || n != want {
			t.Fatalf("sealed %d %v", n, err)
		}
	}
	if stored() == in.Notes {
		t.Fatal("still in clear")
	}
}
