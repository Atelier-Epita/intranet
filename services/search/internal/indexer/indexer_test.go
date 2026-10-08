package indexer

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/search/internal/config"
	"github.com/Atelier-Epita/intranet/services/search/internal/model"
	"github.com/Atelier-Epita/intranet/services/search/internal/sources"
)

type fetcher struct {
	docs map[string]model.Document
	err  error
	kind principal.Kind
}

func (f *fetcher) Fetch(ctx context.Context, typ, id string) (model.Document, bool, error) {
	f.kind = principal.FromContext(ctx).Kind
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

func record(t *testing.T, ev cloudevent.Event) *kgo.Record {
	b, err := json.Marshal(ev)
	if err != nil {
		t.Fatal(err)
	}
	return &kgo.Record{Topic: "x", Value: b}
}

func TestHandle(t *testing.T) {
	at := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	f := &fetcher{docs: map[string]model.Document{"item:I1": {Type: model.TypeItem, ID: "I1", Title: "Perceuse"}}}
	s := &store{upserts: map[string]int64{}, deletes: map[string]int64{}}
	h := &Handler{Fetcher: f, Store: s, Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Now: func() time.Time { return at }}
	ctx := context.Background()
	events := []cloudevent.Event{
		{ID: "e1", Type: "inventory.item.updated", Subject: "I1", Time: at},
		{ID: "e2", Type: "inventory.item.purged", Data: json.RawMessage(`{"item_id":"I2","extra":{"x":1}}`)},
		{ID: "e3", Type: "members.member.erased", Subject: "u1"},
		{ID: "e4", Type: "inventory.stock.moved", Subject: "I1"},
		{ID: "e5", Type: "projects.project.updated", Data: json.RawMessage(`{"name":"no id"}`)},
		{ID: "e6", Type: "projects.project.updated", Data: json.RawMessage(`"scalar"`)},
	}
	for _, ev := range events {
		if err := h.Handle(ctx, record(t, ev)); err != nil {
			t.Fatal(err)
		}
	}
	if s.upserts["item:I1"] != at.UnixMilli() || s.deletes["item:I2"] != at.UnixMilli() || len(s.erased) != 1 || s.erased[0] != "u1" {
		t.Fatalf("store: %+v", s)
	}
	if f.kind != principal.KindService {
		t.Fatal("fetch must run as the service")
	}
	if err := h.Handle(ctx, &kgo.Record{Value: []byte("nope")}); err != nil {
		t.Fatal("malformed events are skipped")
	}
	f.err = errors.New("down")
	if err := h.Handle(ctx, record(t, events[0])); err == nil {
		t.Fatal("fetch errors are retried")
	}
	if TypeOf("finance.purchase.received") != model.TypePurchase || TypeOf("bank.transaction.imported") != "" {
		t.Fatal("type mapping")
	}
}

func TestSourceFetcher(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"id":"P1","name":"Char","site_id":"paris"}`))
	}))
	defer srv.Close()
	f := SourceFetcher{Client: &sources.Client{HTTP: http.DefaultClient, Signer: signer{}},
		Sources: sources.Registry(config.Upstreams{Projects: srv.URL})}
	d, ok, err := f.Fetch(context.Background(), model.TypeProject, "P1")
	if err != nil || !ok || d.Title != "Char" {
		t.Fatalf("fetch: %+v %v %v", d, ok, err)
	}
	if _, ok, _ := f.Fetch(context.Background(), "unknown", "P1"); ok {
		t.Fatal("unknown type")
	}
}

type signer struct{}

func (signer) Sign(principal.Principal) (string, error) { return "tok", nil }
