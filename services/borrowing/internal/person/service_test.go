package person_test

import (
	"bytes"
	"context"
	"net/http"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/person"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

func code(err error) string { return problem.From(err).Code }

func rawPerson(t *testing.T, e *testenv.Env, id string) bson.M {
	t.Helper()
	var m bson.M
	if err := e.Store.Persons.FindOne(context.Background(), bson.D{{Key: "_id", Value: id}}).Decode(&m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestCreateSealsIdentity(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	p := e.Person(t)
	raw := rawPerson(t, e, p.ID)
	for _, field := range []string{"first_name", "last_name", "birth_date", "email", "phone"} {
		if v, _ := raw[field].(string); !strings.HasPrefix(v, "v1:") {
			t.Fatalf("%s not sealed: %q", field, v)
		}
	}
	for _, payload := range e.Raw(t, "") {
		for _, pii := range []string{"Martin", "lodie", "1999-04-01", "elodie@example.org", "12 34"} {
			if bytes.Contains(payload, []byte(pii)) {
				t.Fatalf("PII %q in outbox: %s", pii, payload)
			}
		}
	}
	if len(e.Audits(t, "borrowing.person.create")) != 1 || len(e.Upstream.Photos()) != 1 {
		t.Fatal("audit or photo missing")
	}
	if bytes.Contains(e.Upstream.Photos()[0], testenv.JPEG[:4]) {
		t.Fatal("photo stored in clear")
	}
	v := e.Persons.View(ctx, p)
	if v.DisplayName != "Élodie Martin" || !v.HasPhoto || v.ArchiveAt == nil || len(v.Channels) != 2 {
		t.Fatalf("view %+v", v)
	}
	id, err := e.Persons.Identity(ctx, p)
	if err != nil || id.BirthDate != "1999-04-01" || id.Email != "elodie@example.org" {
		t.Fatalf("identity %+v %v", id, err)
	}
	data, ct, err := e.Persons.Photo(ctx, p)
	if err != nil || ct != "image/jpeg" || !bytes.Equal(data, testenv.JPEG) {
		t.Fatalf("photo %q %v", ct, err)
	}
	if err := e.Persons.AuditRead(ctx, p, "photo"); err != nil {
		t.Fatal(err)
	}
	if r := e.Audits(t, "borrowing.identity.read"); len(r) != 1 || r[0].Refs["field"] != "photo" || r[0].Resource != person.ARN(p.ID).String() {
		t.Fatalf("audit %+v", r)
	}
}

func TestCreateErrors(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	in := testenv.PersonInput()
	if _, err := e.Persons.Create(ctx, person.Input{}, nil); code(err) != "validation_failed" {
		t.Fatalf("invalid: %v", err)
	}
	if _, err := e.Persons.Create(ctx, in, &person.Photo{Data: []byte("%PDF")}); problem.From(err).Status != 415 {
		t.Fatalf("pdf: %v", err)
	}
	if _, err := e.Persons.Create(ctx, in, &person.Photo{Data: make([]byte, testenv.MaxPhotoBytes+1)}); problem.From(err).Status != 413 {
		t.Fatalf("large: %v", err)
	}
	e.Upstream.Force("/"+testenv.Bucket, http.StatusForbidden)
	if _, err := e.Persons.Create(ctx, in, &person.Photo{Data: testenv.JPEG}); problem.From(err).Status != 503 {
		t.Fatalf("storage down: %v", err)
	}
	e.Upstream.Force("/"+testenv.Bucket, 0)
	p, err := e.Persons.Create(ctx, in, nil)
	if err != nil || p.PhotoKey != "" {
		t.Fatalf("no photo: %v", err)
	}
	if _, _, err := e.Persons.Photo(ctx, p); code(err) != "photo_not_found" {
		t.Fatalf("photo: %v", err)
	}
	if _, err := e.Persons.Load(ctx, "bad"); code(err) != "person_not_found" {
		t.Fatalf("load: %v", err)
	}
	if _, err := e.Persons.Load(ctx, "01JZZZZZZZZZZZZZZZZZZZZZZZ"); code(err) != "person_not_found" {
		t.Fatalf("load: %v", err)
	}
}

func TestUpdateAndPhoto(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	p := e.Person(t)
	name, email, same := "Zoé", "", "Martin"
	u, err := e.Persons.Update(ctx, p.ID, person.Patch{FirstName: &name, Email: &email, LastName: &same})
	if err != nil || e.Persons.View(ctx, u).DisplayName != "Zoé Martin" || len(u.Channels) != 1 {
		t.Fatalf("update %+v %v", u, err)
	}
	if again, err := e.Persons.Update(ctx, p.ID, person.Patch{FirstName: &name}); err != nil || again.Version != u.Version {
		t.Fatalf("no-op update changed version: %v", err)
	}
	bad := "x"
	if _, err := e.Persons.Update(ctx, p.ID, person.Patch{BirthDate: &bad}); code(err) != "validation_failed" {
		t.Fatalf("invalid patch: %v", err)
	}
	if hits, _ := e.Persons.List(ctx, person.Filter{Scope: authzclient.Scope{All: true}, Query: "zoe"}, "", 10); len(hits) != 1 {
		t.Fatal("search index not updated")
	}
	old := u.PhotoKey
	r, err := e.Persons.ReplacePhoto(ctx, p.ID, person.Photo{Data: testenv.JPEG})
	if err != nil || r.PhotoKey == old || len(e.Upstream.Photos()) != 1 {
		t.Fatalf("replace %v (blobs %d)", err, len(e.Upstream.Photos()))
	}
	if _, err := e.Persons.ReplacePhoto(ctx, p.ID, person.Photo{Data: []byte("x")}); problem.From(err).Status != 415 {
		t.Fatalf("invalid photo: %v", err)
	}
	if got := e.Events(t, p.ID); len(got) != 3 || got[2] != person.EventPhotoReplaced {
		t.Fatalf("events %v", got)
	}
}

func TestList(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	a := e.Person(t)
	in := testenv.PersonInput()
	in.FirstName, in.SiteID = "Bob", "lyon"
	b, err := e.Persons.Create(ctx, in, nil)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		f    person.Filter
		want int
	}{
		{person.Filter{Scope: authzclient.Scope{All: true}}, 2},
		{person.Filter{Scope: authzclient.Scope{Sites: []string{"paris"}}}, 1},
		{person.Filter{Scope: authzclient.Scope{IDs: []string{b.ID}}}, 1},
		{person.Filter{}, 0},
		{person.Filter{Scope: authzclient.Scope{All: true}, Site: "lyon"}, 1},
		{person.Filter{Scope: authzclient.Scope{All: true}, Status: person.StatusArchived}, 0},
		{person.Filter{Scope: authzclient.Scope{All: true}, Query: "élo mart"}, 1},
	}
	for i, c := range cases {
		got, err := e.Persons.List(ctx, c.f, "", 10)
		if err != nil || len(got) != c.want {
			t.Fatalf("case %d: %d %v", i, len(got), err)
		}
	}
	page, _ := e.Persons.List(ctx, person.Filter{Scope: authzclient.Scope{All: true}}, a.ID, 10)
	if len(page) != 1 || page[0].ID != b.ID {
		t.Fatal("cursor")
	}
}
