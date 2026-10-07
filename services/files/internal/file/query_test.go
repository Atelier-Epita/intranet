package file

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/services/files/internal/testimg"
)

func (e *env) upload(t *testing.T, owner, name string, data []byte) File {
	t.Helper()
	f, err := e.svc.Upload(asUser(), Upload{Owner: owner, Name: name, Data: data})
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestGetAndURL(t *testing.T) {
	e := newEnv(t)
	img := e.upload(t, item, "a.png", testimg.PNG(8, 8))
	got, err := e.svc.Get(asUser(), img.ID)
	if err != nil || got.ID != img.ID || e.authz.last().perm != "inventory.item.read" {
		t.Fatalf("get: %v %+v", err, got)
	}
	l, err := e.svc.URL(asUser(), img.ID, "")
	if err != nil || l.Variant != "original" || !l.ExpiresAt.Equal(e.now.Add(ttl)) || !strings.HasSuffix(l.URL, "/original?ttl=5m0s") {
		t.Fatalf("url: %v %+v", err, l)
	}
	if l, err = e.svc.URL(asUser(), img.ID, "thumb"); err != nil || !strings.Contains(l.URL, "/thumb?") {
		t.Fatalf("thumb: %v %+v", err, l)
	}
	svg := e.upload(t, item, "a.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`))
	if l, err = e.svc.URL(asUser(), svg.ID, "thumb"); err != nil || !strings.Contains(l.URL, "/original?") {
		t.Fatalf("svg thumb: %v %+v", err, l)
	}
	pdf := e.upload(t, item, "a.pdf", []byte("%PDF-1.7"))
	_, err = e.svc.URL(asUser(), pdf.ID, "thumb")
	wantStatus(t, err, http.StatusNotFound)
	e.blobs.failPresign = errBoom
	_, err = e.svc.URL(asUser(), pdf.ID, "original")
	wantStatus(t, err, http.StatusServiceUnavailable)
}

func TestGetErrors(t *testing.T) {
	e := newEnv(t)
	f := e.upload(t, item, "a.txt", []byte("x"))
	for _, id := range []string{"nope", "01JZZZZZZZZZZZZZZZZZZZZZZZ"} {
		_, err := e.svc.Get(asUser(), id)
		wantStatus(t, err, http.StatusNotFound)
	}
	_, err := e.svc.URL(asUser(), "nope", "")
	wantStatus(t, err, http.StatusNotFound)
	delete(e.authz.allow, "inventory.item.read")
	_, err = e.svc.Get(asUser(), f.ID)
	wantStatus(t, err, http.StatusForbidden)
	for field, value := range map[string]string{"owner": "broken", "parents": "broken"} {
		v := any(value)
		if field == "parents" {
			v = bson.A{value}
		}
		_, _ = e.svc.Store.Files.UpdateOne(context.Background(), bson.D{{Key: "_id", Value: f.ID}},
			bson.D{{Key: "$set", Value: bson.D{{Key: field, Value: v}}}})
		_, err = e.svc.Get(asUser(), f.ID)
		wantStatus(t, err, http.StatusInternalServerError)
		_, _ = e.svc.Store.Files.UpdateOne(context.Background(), bson.D{{Key: "_id", Value: f.ID}},
			bson.D{{Key: "$set", Value: bson.D{{Key: "owner", Value: item}}}})
	}
}

func TestList(t *testing.T) {
	e := newEnv(t)
	var ids []string
	for range 3 {
		ids = append(ids, e.upload(t, item, "a.txt", []byte("x")).ID)
	}
	e.upload(t, proj, "b.txt", []byte("y"))
	page, err := e.svc.List(asUser(), item, nil, pagination.Params{Limit: 2})
	if err != nil || len(page.Items) != 2 || page.NextCursor == "" || page.Items[0].ID != ids[0] {
		t.Fatalf("page 1: %v %+v", err, page)
	}
	c, _ := pagination.Decode(page.NextCursor)
	page, err = e.svc.List(asUser(), item, []string{proj}, pagination.Params{Limit: 2, After: c})
	if err != nil || len(page.Items) != 1 || page.NextCursor != "" || page.Items[0].ID != ids[2] {
		t.Fatalf("page 2: %v %+v", err, page)
	}
	if err := e.svc.Delete(asUser(), ids[0]); err != nil {
		t.Fatal(err)
	}
	if page, _ = e.svc.List(asUser(), item, nil, pagination.Params{Limit: 10}); len(page.Items) != 2 {
		t.Fatal("deleted files must not be listed")
	}
	_, err = e.svc.List(asUser(), "bad", nil, pagination.Params{Limit: 1})
	wantStatus(t, err, http.StatusUnprocessableEntity)
	delete(e.authz.allow, "inventory.item.read")
	_, err = e.svc.List(asUser(), item, nil, pagination.Params{Limit: 1})
	wantStatus(t, err, http.StatusForbidden)
}

func TestDeleteAndPurge(t *testing.T) {
	e := newEnv(t)
	f := e.upload(t, item, "a.png", testimg.PNG(8, 8))
	keep := e.upload(t, item, "b.txt", []byte("x"))
	delete(e.authz.allow, "inventory.item.update")
	wantStatus(t, e.svc.Delete(asUser(), f.ID), http.StatusForbidden)
	e.authz.allow["inventory.item.update"] = true
	if err := e.svc.Delete(asUser(), f.ID); err != nil {
		t.Fatal(err)
	}
	if e.outboxCount(t, "files.file.v1") != 3 {
		t.Fatal("deleted event missing")
	}
	wantStatus(t, e.svc.Delete(asUser(), f.ID), http.StatusNotFound)
	_, err := e.svc.Get(asUser(), f.ID)
	wantStatus(t, err, http.StatusNotFound)

	ctx := ServiceContext(context.Background())
	if n, err := e.svc.PurgeDue(ctx); err != nil || n != 0 || e.blobs.count() != 3 {
		t.Fatalf("purged too early: %d %v", n, err)
	}
	e.now = e.now.Add(delay + 1)
	e.blobs.failDelete = errBoom
	if _, err := e.svc.PurgeDue(ctx); err == nil {
		t.Fatal("storage failure must stop the purge")
	}
	e.blobs.failDelete = nil
	if n, err := e.svc.PurgeDue(ctx); err != nil || n != 1 || e.blobs.count() != 1 {
		t.Fatalf("purge: %d %v %d", n, err, e.blobs.count())
	}
	if exists(e, f.ID) {
		t.Fatal("metadata not purged")
	}
	if _, err := e.svc.Get(asUser(), keep.ID); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteByOwner(t *testing.T) {
	e := newEnv(t)
	for range 3 {
		e.upload(t, item, "a.txt", []byte("x"))
	}
	other := e.upload(t, proj, "b.txt", []byte("y"))
	n, err := e.svc.DeleteByOwner(ServiceContext(context.Background()), item)
	if err != nil || n != 3 {
		t.Fatalf("delete by owner: %d %v", n, err)
	}
	if n, _ := e.svc.DeleteByOwner(context.Background(), item); n != 0 {
		t.Fatal("second pass must delete nothing")
	}
	if _, err := e.svc.Get(asUser(), other.ID); err != nil {
		t.Fatal(err)
	}
	_, err = e.svc.DeleteByOwner(context.Background(), "bad")
	wantStatus(t, err, http.StatusUnprocessableEntity)
}

func exists(e *env, id string) bool {
	n, _ := e.svc.Store.Files.CountDocuments(context.Background(), bson.D{{Key: "_id", Value: id}})
	return n > 0
}
