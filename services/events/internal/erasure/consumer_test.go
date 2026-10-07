package erasure_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/pkg/kafkax/kafkatest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/events/internal/erasure"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
	"github.com/Atelier-Epita/intranet/services/events/internal/testenv"
)

const member = "0b9c1f3e-1111-4a5b-8c9d-000000000001"

type fakeTokens struct {
	calls []string
	kinds []principal.Kind
	fail  error
}

func (f *fakeTokens) Erase(ctx context.Context, id string) error {
	f.calls = append(f.calls, id)
	f.kinds = append(f.kinds, principal.FromContext(ctx).Kind)
	return f.fail
}

type fakeEvents struct {
	calls []string
	fail  error
}

func (f *fakeEvents) RemoveInvitee(_ context.Context, id string) (int, error) {
	f.calls = append(f.calls, id)
	return 1, f.fail
}

func record(t *testing.T, typ, subject string, data any) *kgo.Record {
	t.Helper()
	ev, err := cloudevent.New(context.Background(), "members", typ, subject, data)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(ev)
	return &kgo.Record{Topic: erasure.Topic, Value: b}
}

func TestHandler(t *testing.T) {
	tok, evs := &fakeTokens{}, &fakeEvents{}
	h := erasure.Handler(erasure.Eraser{Tokens: tok, Events: evs}, testenv.Logger())
	ctx := context.Background()
	payload := map[string]any{"erased_at": time.Now(), "forced": true, "unknown": map[string]int{"x": 1}}
	for _, r := range []*kgo.Record{
		{Topic: erasure.Topic, Value: []byte("nope")},
		record(t, "members.member.updated", member, payload),
		record(t, erasure.EventErased, "not-a-member", payload),
		record(t, erasure.EventErased, "", payload),
		record(t, erasure.EventErased, member, payload),
		// Upper case subject, and data.id when the subject is missing.
		record(t, erasure.EventErased, "0B9C1F3E-1111-4A5B-8C9D-000000000001", payload),
		record(t, erasure.EventErased, "", map[string]any{"id": member}),
	} {
		if err := h(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	if len(tok.calls) != 3 || len(evs.calls) != 3 || tok.calls[1] != member || evs.calls[2] != member ||
		tok.kinds[0] != principal.KindService {
		t.Fatalf("calls %v %v %v", tok.calls, evs.calls, tok.kinds)
	}
	evs.fail = errors.New("down")
	if err := h(ctx, record(t, erasure.EventErased, member, payload)); err == nil {
		t.Fatal("events error swallowed")
	}
	tok.fail = errors.New("down")
	if err := h(ctx, record(t, erasure.EventErased, member, payload)); err == nil {
		t.Fatal("token error swallowed")
	}
}

// TestKafka consumes an erasure from a real broker against a real store.
func TestKafka(t *testing.T) {
	env := testenv.New(t)
	brokers := kafkatest.Start(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	tok, err := env.Tokens.Issue(testenv.As(member), member)
	if err != nil {
		t.Fatal(err)
	}
	creator := testenv.As("u1")
	e, err := env.Events.Prepare(creator, event.Details{Title: "Bureau", StartsAt: time.Date(2026, 10, 7, 9, 0, 0, 0, time.UTC),
		EndsAt: time.Date(2026, 10, 7, 10, 0, 0, 0, time.UTC), SiteID: "paris", Invitees: event.Invitees{UserIDs: []string{member}}})
	if err == nil {
		e, err = env.Events.Create(creator, e)
	}
	if err != nil {
		t.Fatal(err)
	}

	cfg := kafkax.Config{Brokers: brokers, ClientID: "events-test"}
	p, err := kafkax.NewProducer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	ev, _ := cloudevent.New(ctx, "members", erasure.EventErased, member, map[string]any{"erased_at": time.Now()})
	m, err := outbox.FromEvent(ev)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Publish(ctx, []outbox.Message{m}); err != nil {
		t.Fatal(err)
	}
	eraser := erasure.Eraser{Tokens: env.Tokens, Events: env.Events}
	c, err := kafkax.NewConsumer(cfg, erasure.Group, []string{erasure.Topic}, erasure.Handler(eraser, testenv.Logger()), testenv.Logger())
	if err != nil {
		t.Fatal(err)
	}
	errc := make(chan error, 1)
	go func() { errc <- c.Run(ctx) }()
	for {
		got, err := env.Events.Load(ctx, e.ID)
		if err == nil && len(got.Invitees.UserIDs) == 0 {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("erasure not consumed")
		case <-time.After(100 * time.Millisecond):
		}
	}
	if _, err := env.Tokens.Resolve(ctx, tok.Token); err == nil {
		t.Fatal("calendar token not revoked")
	}
	cancel()
	<-errc
}
