package purchases_test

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
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/purchases"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

const (
	purchase = "01J9ZQ3V5W6X7Y8Z9A0B1C2D3E"
	itemA    = "01J9ZQ3V5W6X7Y8Z9A0B1C2D3A"
)

type fakeItems struct {
	got  []item.Receipt
	fail error
}

func (f *fakeItems) Receive(_ context.Context, _ string, r item.Receipt) (bool, error) {
	f.got = append(f.got, r)
	return len(f.got) == 1, f.fail
}

func record(t *testing.T, typ string, data any) *kgo.Record {
	t.Helper()
	ev, err := cloudevent.New(context.Background(), "finance", typ, purchase, data)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(ev)
	return &kgo.Record{Topic: purchases.Topic, Value: b}
}

func TestHandler(t *testing.T) {
	f := &fakeItems{}
	h := purchases.Handler(f, testenv.Logger())
	ctx := context.Background()
	recs := []*kgo.Record{
		{Value: []byte("{")},
		record(t, "finance.purchase.approved", map[string]any{"purchase_id": purchase}),
		record(t, purchases.EventReceived, map[string]any{"purchase_id": "bad"}),
		record(t, purchases.EventReceived, map[string]any{"purchase_id": purchase, "receipt_seq": -1}),
		record(t, purchases.EventReceived, map[string]any{"purchase_id": purchase, "project_id": "p", "lines": []map[string]any{
			{"line_id": "1", "item_id": itemA, "quantity": 2.5, "quantity_milli": 2500, "unit_cost_cents": 1799},
			{"item_id": itemA, "quantity": 1},
			{"line_id": "3", "item_id": "not-an-id", "quantity": 1},
		}}),
	}
	for _, r := range recs {
		if err := h(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	if len(f.got) != 2 {
		t.Fatalf("receipts %+v", f.got)
	}
	a, b := f.got[0], f.got[1]
	if a.LineID != "1" || a.Quantity != 2.5 || *a.UnitCost != 17.99 || a.ProjectID != "p" || b.LineID != "2" || b.UnitCost != nil || a.Seq != 0 {
		t.Fatalf("receipts %+v %+v", a, b)
	}
	partial := record(t, purchases.EventReceived, map[string]any{"purchase_id": purchase, "receipt_seq": 2,
		"lines": []map[string]any{{"line_id": "1", "item_id": itemA, "quantity_milli": 500}}})
	if err := h(ctx, partial); err != nil || f.got[2].Seq != 2 || f.got[2].Quantity != 0.5 {
		t.Fatalf("partial receipt %+v %v", f.got, err)
	}
	f.fail = errors.New("store down")
	if err := h(ctx, recs[4]); err == nil {
		t.Fatal("store error swallowed")
	}
}

// TestKafka consumes a received purchase twice from a real broker: stock is added once.
func TestKafka(t *testing.T) {
	brokers := kafkatest.Start(t)
	e := testenv.New(t)
	qty := 4.0
	it, err := e.Items.Create(testenv.Ctx(), item.Input{Fields: item.Fields{Kind: item.KindConsumable, Name: "Planche", SiteID: "paris",
		Unit: "piece"}, Quantity: &qty})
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
	r := record(t, purchases.EventReceived, map[string]any{"purchase_id": purchase, "site_id": "paris",
		"lines": []map[string]any{{"line_id": "1", "item_id": it.ID, "quantity": 6, "unit_cost_cents": 250}}})
	msgs := []outbox.Message{{ID: ids.New(), Topic: purchases.Topic, Key: purchase, Value: r.Value},
		{ID: ids.New(), Topic: purchases.Topic, Key: purchase, Value: r.Value}}
	if err := prod.Publish(ctx, msgs); err != nil {
		t.Fatal(err)
	}
	cons, err := kafkax.NewConsumer(cfg, "inventory-test-"+ids.New(), []string{purchases.Topic}, purchases.Handler(e.Items, testenv.Logger()), testenv.Logger())
	if err != nil {
		t.Fatal(err)
	}
	cctx, stop := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- cons.Run(cctx) }()
	defer func() { stop(); <-done }()
	for ctx.Err() == nil {
		got, err := e.Items.Load(ctx, it.ID)
		if err == nil && got.Quantity != nil && *got.Quantity >= 10 {
			time.Sleep(time.Second) // let the duplicate be processed
			got, _ = e.Items.Load(ctx, it.ID)
			if *got.Quantity != 10 || got.UnitCost == nil || *got.UnitCost != 2.5 {
				t.Fatalf("stock %v cost %v", *got.Quantity, got.UnitCost)
			}
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatal("receipt not applied")
}
