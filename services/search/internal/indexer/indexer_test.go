package indexer

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/search/internal/model"
)

type fetcher struct {
	docs map[string]model.Document
	err  error
}

func (f *fetcher) Fetch(_ context.Context, typ, id string) (model.Document, bool, error) {
	d, ok := f.docs[model.Key(typ, id)]
	return d, ok, f.err
}

type store struct {
	upserts map[string]int64
	deletes map[string]int64
	erased  []string
}

func (s *store) Upsert(_ context.Context, d model.Document, v int64) error {
	s.upserts[d.Key()] = v
	return nil
}

func (s *store) Delete(_ context.Context, typ, id string, v int64) error {
	s.deletes[model.Key(typ, id)] = v
	return nil
}

func (s *store) EraseMember(_ context.Context, id string) error {
	s.erased = append(s.erased, id)
	return nil
}

func TestHandle(t *testing.T) {
	at := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	f := &fetcher{docs: map[string]model.Document{"item:I1": {Type: model.TypeItem, ID: "I1", Title: "Perceuse"}}}
	s := &store{upserts: map[string]int64{}, deletes: map[string]int64{}}
	h := &Handler{Fetcher: f, Store: s, Log: testkit.Logger(), Clock: func() time.Time { return at }}
	ctx := context.Background()
	events := []cloudevent.Event{
		{ID: "e1", Type: "inventory.item.updated", Subject: "I1", Time: at},
		{ID: "e2", Type: "inventory.item.purged", Data: json.RawMessage(`{"item_id":"I2","extra":{"x":1}}`)},
		{ID: "e3", Type: "members.member.erased", Subject: "u1"},
		{Type: "inventory.item.updated", Subject: "NOID", Time: at},
		{ID: "e4", Type: "inventory.stock.moved", Subject: "I1"},
		{ID: "e5", Type: "projects.project.updated", Data: json.RawMessage(`{"name":"no id"}`)},
		{ID: "e6", Type: "projects.project.updated", Data: json.RawMessage(`"scalar"`)},
	}
	for _, ev := range events {
		if err := h.Handle(ctx, ev); err != nil {
			t.Fatal(err)
		}
	}
	if s.upserts["item:I1"] != at.UnixMilli() || s.deletes["item:I2"] != at.UnixMilli() || len(s.upserts)+len(s.deletes) != 2 || len(s.erased) != 1 || s.erased[0] != "u1" {
		t.Fatalf("store: %+v", s)
	}
	f.err = errors.New("down")
	if err := h.Handle(ctx, events[0]); err == nil {
		t.Fatal("fetch errors are retried")
	}
	if typeOf("finance.purchase.received") != model.TypePurchase || typeOf("bank.transaction.imported") != "" {
		t.Fatal("type mapping")
	}
}
