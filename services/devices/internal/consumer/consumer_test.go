package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/devices/internal/job"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
)

type fake struct {
	labels []job.LabelRequest
	events []string
	erased []string
	err    error
}

func (f *fake) LabelRequested(_ context.Context, id string, r job.LabelRequest) (model.Job, error) {
	f.labels, f.events = append(f.labels, r), append(f.events, id)
	return model.Job{}, f.err
}

func (f *fake) EraseUser(_ context.Context, uid string) (int, error) {
	f.erased = append(f.erased, uid)
	return 1, f.err
}

func event(typ, subject string, data any) cloudevent.Event {
	raw, _ := json.Marshal(data)
	return cloudevent.Event{ID: "ev-1", Type: typ, Subject: subject, Data: raw}
}

func TestHandler(t *testing.T) {
	f := &fake{}
	h := Handler(f, f, testkit.Logger())
	ctx := context.Background()
	item := "01J0000000000000000000TEMX"
	good := map[string]any{"item_id": item, "site_id": "paris", "short_code": "A-1", "copies": 2}
	for _, rec := range []cloudevent.Event{
		event(LabelRequested, item, map[string]any{"item_id": "bad", "site_id": "paris"}),
		event(LabelRequested, item, map[string]any{"item_id": item, "site_id": "Bad Site"}),
		event(MemberErased, "not-a-member", nil),
		event("inventory.item.created", item, good),
		event(LabelRequested, item, good),
		event(MemberErased, "00000000-0000-4000-8000-0000000000b2", map[string]any{}),
	} {
		if err := h(ctx, rec); err != nil {
			t.Fatal(err)
		}
	}
	if len(f.labels) != 1 || f.labels[0].Copies != 2 || f.events[0] != "ev-1" {
		t.Fatalf("labels %+v %v", f.labels, f.events)
	}
	if len(f.erased) != 1 {
		t.Fatalf("erased %v", f.erased)
	}
	f.err = errors.New("store down")
	if err := h(ctx, event(LabelRequested, item, good)); err == nil {
		t.Fatal("store error not retried")
	}
	if err := h(ctx, event(MemberErased, "00000000-0000-4000-8000-0000000000b2", nil)); err == nil {
		t.Fatal("erasure error not retried")
	}
}

func TestProductionLabelRequests(t *testing.T) {
	f := &fake{}
	h := Handler(f, f, testkit.Logger())
	item := "01J0000000000000000000TEMX"
	good := map[string]any{"item_id": item, "site_id": "paris", "short_code": "P-1", "copies": 1}
	for _, rec := range []cloudevent.Event{
		event(ProductionLabelRequested, item, good),
		event(LabelRequested, item, good),
		event(ProductionLabelRequested, item, map[string]any{"item_id": "bad", "site_id": "paris"}),
	} {
		if err := h(context.Background(), rec); err != nil {
			t.Fatal(err)
		}
	}
	if len(f.labels) != 2 || f.labels[0].Source != "projects" || f.labels[1].Source != "" {
		t.Fatalf("labels %+v", f.labels)
	}
}
