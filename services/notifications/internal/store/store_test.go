package store_test

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/store"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/testenv"
)

func TestStore(t *testing.T) {
	e := testenv.New(t)
	ctx := context.Background()
	docs := []any{
		model.Notification{ID: "n1", UserID: "u", EventID: "e1"},
		model.Notification{ID: "n2", UserID: "u", EventID: "e2"},
	}
	if n, err := store.InsertIgnoringDuplicates(ctx, e.Store.Notifications, docs); err != nil || n != 2 {
		t.Fatalf("insert: %d %v", n, err)
	}
	docs = append(docs, model.Notification{ID: "n3", UserID: "u", EventID: "e3"})
	if n, err := store.InsertIgnoringDuplicates(ctx, e.Store.Notifications, docs); err != nil || n != 1 {
		t.Fatalf("duplicates ignored: %d %v", n, err)
	}
	if n, err := store.InsertIgnoringDuplicates(ctx, e.Store.Notifications, nil); n != 0 || err != nil {
		t.Fatal("empty insert")
	}
	ns, err := store.Page[model.Notification](ctx, e.Store.Notifications, bson.D{}, "n3", 10)
	if err != nil || len(ns) != 2 || ns[0].ID != "n2" {
		t.Fatalf("page: %+v %v", ns, err)
	}
	if _, found, err := store.Get[model.Notification](ctx, e.Store.Notifications, store.ByID("zz")); found || err != nil {
		t.Fatal("missing document")
	}
	if err := e.Store.SetCreator(ctx, "F1", "u1"); err != nil {
		t.Fatal(err)
	}
	_ = e.Store.SetCreator(ctx, "F1", "u2")
	if c, err := e.Store.Creator(ctx, "F1"); err != nil || c != "u1" {
		t.Fatalf("creator kept: %q %v", c, err)
	}
	if c, _ := e.Store.Creator(ctx, "F9"); c != "" {
		t.Fatal("unknown creator")
	}
	if err := e.Store.Publish(ctx, "notifications.test.x", "s", make(chan int)); err == nil {
		t.Fatal("unmarshalable event accepted")
	}
	if _, err := store.Find[model.Notification](ctx, e.Store.Notifications, bson.D{{Key: "$where", Value: 1}}); err == nil {
		t.Fatal("bad filter accepted")
	}
}

func TestTxAuditsOnlyCommittedWrites(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Alice)
	insert := func(id string) func(context.Context) error {
		return func(ctx context.Context) error {
			_, err := e.Store.Broadcasts.InsertOne(ctx, model.Broadcast{ID: id})
			return err
		}
	}
	if err := e.Store.Tx(ctx, []audit.Record{store.Record(ctx, "notifications.broadcast.create", "b1")}, insert("b1")); err != nil {
		t.Fatal(err)
	}
	failed := errors.New("write failed")
	err := e.Store.Tx(ctx, []audit.Record{store.Record(ctx, "notifications.broadcast.create", "b2")}, func(ctx context.Context) error {
		if err := insert("b2")(ctx); err != nil {
			return err
		}
		return failed
	})
	if !errors.Is(err, failed) {
		t.Fatalf("Tx() = %v, want %v", err, failed)
	}
	if n := testenv.Count(t, e.Store.Broadcasts, bson.D{}); n != 1 {
		t.Fatalf("broadcasts = %d, want the rolled back insert discarded", n)
	}
	recs := e.Audits(t, "notifications.broadcast.create")
	if len(recs) != 1 || recs[0].Resource != "b1" || recs[0].ActorID != testenv.Alice || recs[0].Outcome != audit.Success {
		t.Fatalf("audits: %+v", recs)
	}
}
