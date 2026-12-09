package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/devices/internal/job"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/testenv"
)

type fake struct {
	labels []job.LabelRequest
	events []string
	erased []string
	actor  principal.Principal
	err    error
}

func (f *fake) LabelRequested(ctx context.Context, id string, r job.LabelRequest) (model.Job, error) {
	f.labels, f.events, f.actor = append(f.labels, r), append(f.events, id), principal.FromContext(ctx)
	return model.Job{}, f.err
}

func (f *fake) EraseUser(_ context.Context, uid string) (int, error) {
	f.erased = append(f.erased, uid)
	return 1, f.err
}

func record(t *testing.T, typ, subject string, data any) *kgo.Record {
	t.Helper()
	raw, _ := json.Marshal(data)
	ev := map[string]any{"specversion": "1.0", "id": "ev-1", "source": "x", "type": typ, "subject": subject, "data": json.RawMessage(raw)}
	b, _ := json.Marshal(ev)
	return &kgo.Record{Topic: "t", Value: b}
}

func TestHandler(t *testing.T) {
	f := &fake{}
	h := Handler(f, f, testenv.Logger())
	ctx := context.Background()
	item := "01J0000000000000000000TEMX"
	good := map[string]any{"item_id": item, "site_id": "paris", "short_code": "A-1", "copies": 2}
	for _, rec := range []*kgo.Record{
		{Value: []byte("garbage")},
		record(t, LabelRequested, item, map[string]any{"item_id": "bad", "site_id": "paris"}),
		record(t, LabelRequested, item, map[string]any{"item_id": item, "site_id": "Bad Site"}),
		record(t, MemberErased, "not-a-member", nil),
		record(t, "inventory.item.created", item, good),
		record(t, LabelRequested, item, good),
		record(t, MemberErased, "00000000-0000-4000-8000-0000000000b2", map[string]any{}),
	} {
		if err := h(ctx, rec); err != nil {
			t.Fatal(err)
		}
	}
	if len(f.labels) != 1 || f.labels[0].Copies != 2 || f.events[0] != "ev-1" || f.actor.Kind != principal.KindService {
		t.Fatalf("labels %+v %v %+v", f.labels, f.events, f.actor)
	}
	if len(f.erased) != 1 {
		t.Fatalf("erased %v", f.erased)
	}
	f.err = errors.New("store down")
	if err := h(ctx, record(t, LabelRequested, item, good)); err == nil {
		t.Fatal("store error not retried")
	}
	if err := h(ctx, record(t, MemberErased, "00000000-0000-4000-8000-0000000000b2", nil)); err == nil {
		t.Fatal("erasure error not retried")
	}
}

func TestSalesLabelRequests(t *testing.T) {
	f := &fake{}
	h := Handler(f, f, testenv.Logger())
	item := "01J0000000000000000000TEMX"
	good := map[string]any{"item_id": item, "site_id": "paris", "short_code": "P-1", "copies": 1}
	for _, rec := range []*kgo.Record{
		record(t, SalesLabelRequested, item, good),
		record(t, LabelRequested, item, good),
		record(t, SalesLabelRequested, item, map[string]any{"item_id": "bad", "site_id": "paris"}),
	} {
		if err := h(context.Background(), rec); err != nil {
			t.Fatal(err)
		}
	}
	if len(f.labels) != 2 || f.labels[0].Source != "sales" || f.labels[1].Source != "" {
		t.Fatalf("labels %+v", f.labels)
	}
	if len(Topics) != 3 || Topics[1] != "sales.label.v1" {
		t.Fatalf("topics %v", Topics)
	}
}
