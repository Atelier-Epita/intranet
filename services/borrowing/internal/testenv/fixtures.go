package testenv

import (
	"context"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/person"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
)

// Fixed identities.
const (
	Site   = "paris"
	Admin  = "00000000-0000-4000-8000-000000000001"
	Member = "00000000-0000-4000-8000-000000000002"
	Other  = "00000000-0000-4000-8000-000000000003"
)

// JPEG is a tiny payload sniffed as image/jpeg.
var JPEG = append([]byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00"), make([]byte, 64)...)

// Item registers an available item of site and returns it.
func (e *Env) Item(site string) clients.Item {
	id := ids.New()
	it := clients.Item{ID: id, Name: "Perceuse " + id[20:], SiteID: site, Status: clients.StatusAvailable, ShortCode: "A-" + id[16:]}
	e.Upstream.AddItem(it)
	return it
}

// Items registers n available items of Site and returns their IDs.
func (e *Env) Items(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = e.Item(Site).ID
	}
	return out
}

// PersonInput is a valid external person.
func PersonInput() person.Input {
	return person.Input{FirstName: "Élodie", LastName: "Martin", BirthDate: "1999-04-01", Email: "elodie@example.org",
		Phone: "+33 6 12 34 56 78", DocumentType: "fr_id_card", SiteID: Site}
}

// Person creates an external person with an ID photo.
func (e *Env) Person(t testing.TB) person.Person {
	t.Helper()
	p, err := e.Persons.Create(testkit.As(Admin), PersonInput(), &person.Photo{Data: JPEG})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// MemberInput is a sheet borrowed by Member.
func (e *Env) MemberInput(items ...string) sheet.Input {
	return sheet.Input{SiteID: Site, Borrower: sheet.BorrowerInput{Kind: sheet.KindMember, MemberID: Member, DisplayName: "Ada Lovelace"},
		ItemIDs: items, DueAt: e.Clock.Now().Add(72 * time.Hour), Purpose: "atelier"}
}

// ExternalInput is a sheet borrowed by an external person.
func (e *Env) ExternalInput(personID string, items ...string) sheet.Input {
	return sheet.Input{SiteID: Site, Borrower: sheet.BorrowerInput{Kind: sheet.KindExternal, PersonID: personID},
		ItemIDs: items, DueAt: e.Clock.Now().Add(72 * time.Hour)}
}

// Sign sends sh for signature, completes the envelope and applies it: sh is then pending approval.
func (e *Env) Sign(t testing.TB, sh sheet.Sheet) sheet.Sheet {
	t.Helper()
	sh, err := e.Sheets.RequestSignature(testkit.As(Admin), sh.ID)
	if err != nil {
		t.Fatal(err)
	}
	env := e.Upstream.CloseEnvelope(sh.Signing.EnvelopeID, signing.StatusCompleted)
	if sh, err = e.Sheets.Apply(Service(), env); err != nil {
		t.Fatal(err)
	}
	return sh
}

// Photo registers a photo file of sh and returns its ID.
func (e *Env) Photo(sh sheet.Sheet) string {
	id := ids.New()
	e.Upstream.AddFile(id, sh.ARN().String(), JPEG)
	return id
}

// Ongoing creates, submits and approves a sheet as Admin.
func (e *Env) Ongoing(t testing.TB, in sheet.Input) sheet.Sheet {
	t.Helper()
	ctx := testkit.As(Admin)
	sh, err := e.Sheets.Create(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	e.Sign(t, sh)
	if sh, err = e.Sheets.Approve(ctx, sh.ID); err != nil {
		t.Fatal(err)
	}
	return sh
}

// Events returns the event types stored for an aggregate, in order.
func (e *Env) Events(t testing.TB, id string) []string {
	t.Helper()
	evs, err := e.Store.Events.Load(context.Background(), id, 0)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, len(evs))
	for i, ev := range evs {
		out[i] = ev.Type
	}
	return out
}

// RefuseWrites makes MongoDB reject the documents written to a collection until restore is called.
func (e *Env) RefuseWrites(t testing.TB, collection string) (restore func()) {
	t.Helper()
	ctx := context.Background()
	_ = e.DB.CreateCollection(ctx, collection) // fails when it exists
	validate := func(rule bson.D) {
		t.Helper()
		if err := e.DB.RunCommand(ctx, bson.D{{Key: "collMod", Value: collection}, {Key: "validator", Value: rule}}).Err(); err != nil {
			t.Fatal(err)
		}
	}
	validate(bson.D{{Key: "refused", Value: true}})
	return func() { validate(bson.D{}) }
}
