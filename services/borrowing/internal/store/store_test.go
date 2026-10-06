package store_test

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/store"
)

type doc struct {
	ID   string `bson:"_id"`
	Name string `bson:"name"`
}

func TestStore(t *testing.T) {
	client, db := mongotest.Start(t)
	s := store.New(client, db)
	ctx := principal.WithContext(context.Background(), principal.Principal{ID: "u1", Kind: principal.KindUser})
	if err := s.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	rec := store.Record(ctx, "borrowing.sheet.test", "atl:borrowing:paris:sheet/1")
	if rec.ActorID != "u1" || rec.Service != store.Service {
		t.Fatalf("record %+v", rec)
	}
	err := s.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		_, err := s.Sheets.InsertMany(ctx, []any{doc{ID: "a", Name: "A"}, doc{ID: "b", Name: "B"}, doc{ID: "c", Name: "C"}})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	boom := errors.New("boom")
	if err := s.Tx(ctx, nil, func(context.Context) error { return boom }); !errors.Is(err, boom) {
		t.Fatalf("tx error %v", err)
	}
	page, err := store.Page[doc](ctx, s.Sheets, bson.D{}, "a", 1)
	if err != nil || len(page) != 1 || page[0].ID != "b" {
		t.Fatalf("page %v %v", page, err)
	}
	if d, found, err := store.Get[doc](ctx, s.Sheets, "c"); err != nil || !found || d.Name != "C" {
		t.Fatalf("get %v %v", d, err)
	}
	if _, found, err := store.Get[doc](ctx, s.Sheets, "z"); err != nil || found {
		t.Fatal("missing doc found")
	}
	n, _ := db.Collection("outbox").CountDocuments(ctx, bson.D{})
	if n != 1 {
		t.Fatalf("outbox %d", n)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := store.Page[doc](cancelled, s.Sheets, bson.D{}, "", 1); err == nil {
		t.Fatal("cancelled page")
	}
	if _, _, err := store.Get[doc](cancelled, s.Sheets, "a"); err == nil {
		t.Fatal("cancelled get")
	}
	if err := s.EnsureIndexes(cancelled); err == nil {
		t.Fatal("cancelled indexes")
	}
}
