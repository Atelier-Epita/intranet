package person_test

import (
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/person"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

func archived(t *testing.T, e *testenv.Env) person.Person {
	t.Helper()
	p := e.Person(t)
	e.Clock.Advance(testenv.PhotoRetention + time.Hour)
	run(t, e.Persons.ArchiveDue, 1)
	return load(t, e, p.ID)
}

// TestArchivedAdditions deletes the photo and contact added to an archived person after the same delay.
func TestArchivedAdditions(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	photo, contact := archived(t, e), archived(t, e)
	if _, err := e.Persons.ReplacePhoto(ctx, photo.ID, person.Photo{Data: testenv.JPEG}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Persons.Update(ctx, contact.ID, person.Patch{Email: new("elodie@example.org")}); err != nil {
		t.Fatal(err)
	}
	run(t, e.Persons.ArchiveDue, 0)
	e.Clock.Advance(testenv.PhotoRetention)
	run(t, e.Persons.ArchiveDue, 2)
	for _, was := range []person.Person{photo, contact} {
		p := load(t, e, was.ID)
		if p.PhotoKey != "" || p.Email != "" || p.ArchiveAt != nil || p.Status != person.StatusArchived || !p.ShredAt.Equal(*was.ShredAt) {
			t.Errorf("person %+v", p)
		}
	}
	if len(e.Upstream.Photos()) != 0 {
		t.Error("photo left")
	}
}

// TestOlderArchivedAdditions also dates the additions made before they had a retention.
func TestOlderArchivedAdditions(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	p := archived(t, e)
	if _, err := e.Persons.ReplacePhoto(ctx, p.ID, person.Photo{Data: testenv.JPEG}); err != nil {
		t.Fatal(err)
	}
	unset := bson.D{{Key: "$unset", Value: bson.D{{Key: "archive_at", Value: ""}}}}
	if _, err := e.Store.Persons.UpdateOne(ctx, mongox.ByID(p.ID), unset); err != nil {
		t.Fatal(err)
	}
	run(t, e.Persons.ArchiveDue, 0)
	e.Clock.Advance(testenv.PhotoRetention)
	run(t, e.Persons.ArchiveDue, 1)
	if len(e.Upstream.Photos()) != 0 {
		t.Error("photo left")
	}
}

// contacts counts the stored and published events of a person holding a contact.
func contacts(t *testing.T, e *testenv.Env, id string) (n int) {
	t.Helper()
	evs, err := e.Store.Events.Load(t.Context(), id, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, ev := range evs {
		for _, field := range []string{"email", "phone"} {
			if _, err := ev.Data.LookupErr("pii", field); err == nil {
				n++
			}
		}
	}
	return n
}

// TestNoContactInEvents keeps the contact out of the events, and removes it from those of older versions.
func TestNoContactInEvents(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	p, other := e.Person(t), e.Person(t)
	if _, err := e.Persons.Update(ctx, p.ID, person.Patch{Phone: new("+33 6 00 00 00 00")}); err != nil {
		t.Fatal(err)
	}
	if n := contacts(t, e, p.ID); n != 0 {
		t.Fatalf("%d contacts in the events", n)
	}
	for _, ev := range e.Published(t, "borrowing.person.v1", person.EventCreated) {
		var d person.CreatedData
		if err := ev.Decode(&d); err != nil || d.PII.LastName == "" || d.PII.Email+d.PII.Phone != "" {
			t.Fatalf("published %+v %v", d.PII, err)
		}
	}
	older := bson.D{{Key: "$set", Value: bson.D{{Key: "data.pii.email", Value: "v1:x"}, {Key: "data.pii.phone", Value: "v1:x"}}}}
	if _, err := e.DB.Collection("events").UpdateMany(ctx, bson.D{{Key: "type", Value: person.EventCreated}}, older); err != nil {
		t.Fatal(err)
	}
	e.Clock.Advance(testenv.PhotoRetention + time.Hour)
	run(t, e.Persons.ArchiveDue, 2)
	if n := contacts(t, e, p.ID) + contacts(t, e, other.ID); n != 0 {
		t.Fatalf("%d contacts left after the archive", n)
	}
	if _, err := e.DB.Collection("events").UpdateMany(ctx, bson.D{{Key: "type", Value: person.EventCreated}}, older); err != nil {
		t.Fatal(err)
	}
	if n, err := e.Store.DropEventContacts(ctx, ""); n != 2 || err != nil || contacts(t, e, p.ID) != 0 {
		t.Fatalf("start: %d %v", n, err)
	}
	evs, err := e.Store.Events.Load(ctx, p.ID, 0)
	if err != nil || evs[0].Data.Lookup("pii", "last_name").StringValue() == "" {
		t.Fatalf("name lost: %v", err)
	}
}
