package person_test

import (
	"bytes"
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/person"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

func unavailable(t *testing.T, what string, err error) {
	t.Helper()
	if problem.From(err).Status != 503 {
		t.Errorf("%s: %v, want 503", what, err)
	}
}

// TestFailedWrites leaves no orphan photo, and keeps the current one, when a write fails.
func TestFailedWrites(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	p := e.Person(t)
	photo := person.Photo{Data: append(bytes.Clone(testenv.JPEG), 1)}
	restore := e.RefuseWrites(t, "outbox")
	_, err := e.Persons.Create(ctx, testenv.PersonInput(), &photo)
	unavailable(t, "create", err)
	_, err = e.Persons.ReplacePhoto(ctx, p.ID, photo)
	unavailable(t, "replace photo", err)
	_, err = e.Persons.Update(ctx, p.ID, person.Patch{LastName: new("Durand")})
	unavailable(t, "update", err)
	got := load(t, e, p.ID)
	if data, _, err := e.Persons.Photo(ctx, got); err != nil || !bytes.Equal(data, testenv.JPEG) || len(e.Upstream.Photos()) != 1 {
		t.Errorf("photo changed: %v, %d stored", err, len(e.Upstream.Photos()))
	}
	if name := e.Persons.DisplayName(ctx, got); name != "Élodie Martin" {
		t.Errorf("name %q", name)
	}
	restore()

	e.RefuseWrites(t, "data_keys")
	_, err = e.Persons.Create(ctx, testenv.PersonInput(), &photo)
	unavailable(t, "create without key", err)
	if n, _ := e.Store.Persons.CountDocuments(ctx, bson.D{}); n != 1 || len(e.Upstream.Photos()) != 1 {
		t.Errorf("%d persons and %d photos stored", n, len(e.Upstream.Photos()))
	}
}

func TestDatabaseOutage(t *testing.T) {
	e := testenv.New(t)
	_ = e.Store.Client.Disconnect(context.Background())
	for name, job := range map[string]func(context.Context) (int, error){
		"settle": e.Persons.SettleHeld, "archive": e.Persons.ArchiveDue, "shred": e.Persons.ShredDue,
	} {
		_, err := job(testenv.Service())
		unavailable(t, name, err)
	}
	_, err := e.Persons.Settle(testenv.Service(), "01JZZZZZZZZZZZZZZZZZZZZZZZ")
	unavailable(t, "settle one", err)
}

// TestUnreadableIdentity covers a key destroyed before its person was marked as erased (interrupted
// shredding) and corrupted data.
func TestUnreadableIdentity(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	shredded, corrupted := e.Person(t), e.Person(t)
	if err := e.Persons.Keys.Shred(ctx, shredded.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Persons.Identity(ctx, shredded); code(err) != "person_shredded" {
		t.Errorf("identity without key: %v", err)
	}
	if _, _, err := e.Persons.Photo(ctx, shredded); code(err) != "photo_not_found" {
		t.Errorf("photo without key: %v", err)
	}
	corrupted.LastName = shredded.LastName
	if _, err := e.Persons.Identity(ctx, corrupted); problem.From(err).Status != 500 {
		t.Errorf("corrupted identity: %v", err)
	}
	for _, p := range []person.Person{shredded, corrupted} {
		if name := e.Persons.DisplayName(ctx, p); name != person.Pseudonym(p.ID) {
			t.Errorf("display name %q", name)
		}
	}
}
