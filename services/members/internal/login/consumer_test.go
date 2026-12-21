package login_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/services/members/internal/login"
	"github.com/Atelier-Epita/intranet/services/members/internal/testenv"
)

type recorder struct {
	ids []string
	err error
}

func (r *recorder) EnsureFromLogin(_ context.Context, id string) error {
	r.ids = append(r.ids, id)
	return r.err
}

func event(t *testing.T, typ string, data any) *kgo.Record {
	t.Helper()
	ev, err := cloudevent.New(context.Background(), "gateway", typ, "u1", data)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(ev)
	return &kgo.Record{Topic: login.SessionTopic, Value: b}
}

func TestHandler(t *testing.T) {
	r := &recorder{}
	h := login.Handler(r, testenv.Logger())
	created := event(t, "gateway.session.created", map[string]any{"user_id": "u1", "method": "oidc"})
	for _, rec := range []*kgo.Record{
		created,
		{Value: []byte("{")},
		event(t, "gateway.session.created", map[string]any{"method": "oidc"}),
		event(t, "gateway.session.created", "not an object"),
		event(t, "gateway.session.failed", map[string]any{"user_id": "u2"}),
		event(t, "gateway.session.ended", map[string]any{"user_id": "u3"}),
	} {
		if err := h(context.Background(), rec); err != nil {
			t.Fatal(err)
		}
	}
	if len(r.ids) != 1 || r.ids[0] != "u1" {
		t.Fatalf("ensured: %v", r.ids)
	}
	r.err = errors.New("down")
	if err := h(context.Background(), created); !errors.Is(err, r.err) {
		t.Fatalf("error not returned for retry: %v", err)
	}
}
