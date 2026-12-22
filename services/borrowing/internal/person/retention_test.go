package person_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/person"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

func load(t *testing.T, e *testenv.Env, id string) person.Person {
	t.Helper()
	p, err := e.Persons.Load(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func run(t *testing.T, fn func(context.Context) (int, error), want int) {
	t.Helper()
	n, err := fn(testenv.Service())
	if err != nil || n != want {
		t.Fatalf("job handled %d (want %d): %v", n, want, err)
	}
}

// TestRetention follows an external borrower from checkout to crypto-shredding.
func TestRetention(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	p := e.Person(t)
	items := e.Items(2)
	sh := e.Ongoing(t, e.ExternalInput(p.ID, items...))
	if held := load(t, e, p.ID); held.ArchiveAt != nil || held.ShredAt != nil {
		t.Fatal("retention not suspended while borrowing")
	}
	e.Clock.Advance(48 * time.Hour)
	run(t, e.Persons.ArchiveDue, 0)
	run(t, e.Persons.SettleHeld, 0)
	if _, err := e.Sheets.Return(ctx, sh.ID, sheet.ReturnInput{ItemIDs: items}); err != nil {
		t.Fatal(err)
	}
	settled := load(t, e, p.ID)
	if settled.ArchiveAt == nil || !settled.ArchiveAt.Equal(e.Clock.Now().Add(testenv.PhotoRetention)) {
		t.Fatalf("photo retention not started: %v", settled.ArchiveAt)
	}
	e.Clock.Advance(23 * time.Hour)
	run(t, e.Persons.ArchiveDue, 0)
	e.Clock.Advance(2 * time.Hour)
	run(t, e.Persons.ArchiveDue, 1)
	archived := load(t, e, p.ID)
	if archived.Status != person.StatusArchived || archived.PhotoKey != "" || archived.Email != "" || len(e.Upstream.Photos()) != 0 {
		t.Fatalf("archive %+v", archived)
	}
	id, err := e.Persons.Identity(ctx, archived)
	if err != nil || id.LastName != "Martin" || id.BirthDate != "1999-04-01" || id.Phone != "" {
		t.Fatalf("archived identity %+v %v", id, err)
	}
	e.Clock.Advance(testenv.ArchiveRetention)
	run(t, e.Persons.ShredDue, 1)
	shredded := load(t, e, p.ID)
	if shredded.Status != person.StatusShredded || shredded.LastName != "" || len(shredded.SearchTerms) != 0 {
		t.Fatalf("shred %+v", shredded)
	}
	if _, err := e.Persons.Identity(ctx, shredded); problem.From(err).Code != "person_shredded" {
		t.Fatalf("identity after shred: %v", err)
	}
	if v := e.Persons.View(ctx, shredded); v.DisplayName != person.Pseudonym(p.ID) {
		t.Fatalf("display %q", v.DisplayName)
	}
	got, _ := e.Sheets.Load(ctx, sh.ID)
	if !got.Borrower.Erased || len(got.SearchTerms) != 0 || e.Sheets.View(ctx, got).Borrower.DisplayName != person.Pseudonym(p.ID) {
		t.Fatalf("sheet not pseudonymised: %+v", got.Borrower)
	}
	want := []string{person.EventCreated, person.EventArchived, person.EventShredded}
	if evs := e.Events(t, p.ID); len(evs) != 3 || evs[1] != want[1] || evs[2] != want[2] {
		t.Fatalf("events %v", evs)
	}
	_, err0 := e.Sheets.Create(ctx, e.ExternalInput(p.ID))
	_, err1 := e.Persons.Hold(ctx, p.ID, "paris")
	_, err2 := e.Persons.ReplacePhoto(ctx, p.ID, person.Photo{})
	_, err3 := e.Persons.Update(ctx, p.ID, person.Patch{})
	for _, err := range []error{err0, err1, err2, err3} {
		if problem.From(err).Code != "person_shredded" {
			t.Fatalf("shredded person changed: %v", err)
		}
	}
}

// TestRetentionHeld never archives or shreds a person with an unresolved sheet.
func TestRetentionHeld(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	p := e.Person(t)
	e.Ongoing(t, e.ExternalInput(p.ID, e.Items(1)...))
	past := e.Clock.Now().Add(-time.Hour)
	_, err := e.Store.Persons.UpdateOne(ctx, bson.D{{Key: "_id", Value: p.ID}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "archive_at", Value: past}, {Key: "shred_at", Value: past}}}})
	if err != nil {
		t.Fatal(err)
	}
	run(t, e.Persons.ArchiveDue, 0)
	run(t, e.Persons.ShredDue, 0)
	if got := load(t, e, p.ID); got.Status != person.StatusActive || got.ArchiveAt != nil || got.ShredAt != nil || got.PhotoKey == "" {
		t.Fatalf("held person changed %+v", got)
	}
}

// TestArchivedReactivated keeps the archived identity when the person borrows again.
func TestArchivedReactivated(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	p := e.Person(t)
	e.Clock.Advance(25 * time.Hour)
	run(t, e.Persons.ArchiveDue, 1)
	sh, err := e.Sheets.Create(ctx, e.ExternalInput(p.ID, e.Items(1)...))
	if err != nil {
		t.Fatal(err)
	}
	if got := load(t, e, p.ID); got.Status != person.StatusActive || got.ShredAt != nil {
		t.Fatalf("not reactivated %+v", got)
	}
	if _, err := e.Sheets.RequestSignature(ctx, sh.ID); problem.From(err).Code != "identity_photo_required" {
		t.Fatalf("submit without photo: %v", err)
	}
	if _, err := e.Sheets.Cancel(ctx, sh.ID); err != nil {
		t.Fatal(err)
	}
	if got := load(t, e, p.ID); got.ArchiveAt == nil || got.ShredAt == nil {
		t.Fatal("retention not restarted after cancel")
	}
}

// TestSettleHeld restarts the retention of persons whose settle failed.
func TestSettleHeld(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	p := e.Person(t)
	_, err := e.Store.Persons.UpdateOne(ctx, bson.D{{Key: "_id", Value: p.ID}},
		bson.D{{Key: "$unset", Value: bson.D{{Key: "archive_at", Value: ""}, {Key: "shred_at", Value: ""}}}})
	if err != nil {
		t.Fatal(err)
	}
	run(t, e.Persons.SettleHeld, 1)
	if got := load(t, e, p.ID); got.ArchiveAt == nil || got.ShredAt == nil {
		t.Fatal("not settled")
	}
}

func TestRetentionStorageDown(t *testing.T) {
	e := testenv.New(t)
	p := e.Person(t)
	e.Clock.Advance(25 * time.Hour)
	e.Upstream.Force("/"+testenv.Bucket, http.StatusForbidden)
	ctx := testenv.Service()
	if n, err := e.Persons.ArchiveDue(ctx); n != 0 || err == nil {
		t.Fatalf("archive with storage down: %d %v", n, err)
	}
	if got := load(t, e, p.ID); got.Status != person.StatusActive {
		t.Fatal("archived without deleting the photo")
	}
	e.Clock.Advance(testenv.ArchiveRetention)
	if n, err := e.Persons.ShredDue(ctx); n != 0 || err == nil {
		t.Fatalf("shred with storage down: %d %v", n, err)
	}
	e.Upstream.Force("/"+testenv.Bucket, 0)
	run(t, e.Persons.ShredDue, 1)
	if len(e.Upstream.Photos()) != 0 {
		t.Fatal("photo kept after shred")
	}
}
