package custody_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/pkg/kafkax/kafkatest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/custody"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

const topic = "borrowing.sheet.v1"

type fakeItems struct {
	calls []string
	fail  error
}

func (f *fakeItems) CheckOut(_ context.Context, id, sheet string) error {
	f.calls = append(f.calls, "out:"+id+":"+sheet)
	return f.fail
}

func (f *fakeItems) Return(_ context.Context, id, sheet string) error {
	f.calls = append(f.calls, "in:"+id+":"+sheet)
	return f.fail
}

func record(t *testing.T, typ string, data any) *kgo.Record {
	t.Helper()
	ev, err := cloudevent.New(context.Background(), "borrowing", typ, "s1", data)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(ev)
	return &kgo.Record{Topic: topic, Value: b}
}

func TestHandler(t *testing.T) {
	f := &fakeItems{}
	h := custody.Handler(f, testenv.Logger())
	ctx := context.Background()
	recs := []*kgo.Record{
		{Topic: topic, Value: []byte("not json")},
		record(t, "borrowing.sheet.created", map[string]any{"sheet_id": "s1"}),
		record(t, custody.EventCheckedOut, map[string]any{"item_ids": []string{"a"}}),
		record(t, custody.EventCheckedOut, map[string]any{"sheet_id": "s1", "site_id": "paris", "item_ids": []string{"a", "b"}, "extra": 1}),
		record(t, custody.EventItemsReturned, map[string]any{"sheet_id": "s1", "item_ids": []string{"a"}}),
	}
	for _, r := range recs {
		if err := h(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"out:a:s1", "out:b:s1", "in:a:s1"}
	if len(f.calls) != len(want) || f.calls[0] != want[0] || f.calls[2] != want[2] {
		t.Fatalf("calls %v", f.calls)
	}
	f.fail = errors.New("store down")
	if err := h(ctx, recs[3]); err == nil {
		t.Fatal("store error swallowed")
	}
}

// TestKafka consumes borrowing events from a real broker and updates item statuses.
func TestKafka(t *testing.T) {
	brokers := kafkatest.Start(t)
	e := testenv.New(t)
	it, err := e.Items.Create(testenv.Ctx(), item.Input{Fields: item.Fields{Kind: item.KindTool, Name: "Perceuse", SiteID: "paris"}})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cfg := kafkax.Config{Brokers: brokers, ClientID: "inventory-test"}
	prod, err := kafkax.NewProducer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer prod.Close()
	var msgs []outbox.Message
	for _, typ := range []string{custody.EventCheckedOut, custody.EventCheckedOut} {
		r := record(t, typ, map[string]any{"sheet_id": "s1", "site_id": "paris", "item_ids": []string{it.ID, "unknown"}})
		msgs = append(msgs, outbox.Message{ID: ids.New(), Topic: topic, Key: "s1", Value: r.Value})
	}
	if err := prod.Publish(ctx, msgs); err != nil {
		t.Fatal(err)
	}
	cons, err := kafkax.NewConsumer(cfg, "inventory-test-"+ids.New(), []string{topic}, custody.Handler(e.Items, testenv.Logger()), testenv.Logger())
	if err != nil {
		t.Fatal(err)
	}
	cctx, stop := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- cons.Run(cctx) }()
	defer func() { stop(); <-done }()
	for ctx.Err() == nil {
		got, err := e.Items.Load(ctx, it.ID)
		if err == nil && got.Status == item.StatusBorrowed {
			if got.Version != 2 || got.UseCount != 1 {
				t.Fatalf("duplicate event applied twice: %+v", got)
			}
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatal("checkout not applied")
}
