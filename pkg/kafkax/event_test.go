package kafkax

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

func TestEvents(t *testing.T) {
	boom := errors.New("boom")
	var got principal.Principal
	h := Events("things", slog.New(slog.NewTextHandler(io.Discard, nil)), func(ctx context.Context, ev cloudevent.Event) error {
		got = principal.FromContext(ctx)
		if ev.Subject != "T1" {
			t.Errorf("event %+v", ev)
		}
		return boom
	})
	if err := h(context.Background(), &kgo.Record{Value: []byte("nope")}); err != nil || got.ID != "" {
		t.Fatalf("malformed record not skipped: %v", err)
	}
	ev, err := cloudevent.New(context.Background(), "x", "x.thing.created", "T1", nil)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(ev)
	if err := h(context.Background(), &kgo.Record{Value: b}); !errors.Is(err, boom) {
		t.Fatalf("error swallowed: %v", err)
	}
	if got.ID != "things" || got.Kind != principal.KindService || got.RequestID != ev.ID {
		t.Fatalf("principal %+v", got)
	}
}
