package erasure_test

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/pkg/kafkax/kafkatest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/erasure"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

type fakeEraser struct {
	mu    sync.Mutex
	calls []string
	kinds []principal.Kind
	done  bool
	fail  error
	seen  chan string
}

func (f *fakeEraser) EraseMember(ctx context.Context, id string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, id)
	f.kinds = append(f.kinds, principal.FromContext(ctx).Kind)
	if f.seen != nil {
		f.seen <- id
	}
	return f.done, f.fail
}

func event(t *testing.T, typ, subject string) cloudevent.Event {
	t.Helper()
	ev, err := cloudevent.New(context.Background(), "members", typ, subject, map[string]any{"erased_at": time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	return ev
}

func record(t *testing.T, typ, subject string) *kgo.Record {
	b, _ := json.Marshal(event(t, typ, subject))
	return &kgo.Record{Topic: erasure.Topic, Value: b}
}

func TestHandler(t *testing.T) {
	f := &fakeEraser{}
	h := erasure.Handler(f, testenv.Logger())
	ctx := context.Background()
	for _, r := range []*kgo.Record{
		{Topic: erasure.Topic, Value: []byte("nope")},
		record(t, "members.member.updated", testenv.Member),
		record(t, erasure.EventErased, "not-a-member"),
		record(t, erasure.EventErased, testenv.Member),
	} {
		if err := h(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	if len(f.calls) != 1 || f.calls[0] != testenv.Member || f.kinds[0] != principal.KindService {
		t.Fatalf("calls %v %v", f.calls, f.kinds)
	}
	f.fail = errors.New("down")
	if err := h(ctx, record(t, erasure.EventErased, testenv.Member)); err == nil {
		t.Fatal("store error swallowed")
	}
}

// TestKafka consumes an erasure from a real broker.
func TestKafka(t *testing.T) {
	brokers := kafkatest.Start(t)
	cfg := kafkax.Config{Brokers: brokers, ClientID: "borrowing-test"}
	p, err := kafkax.NewProducer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	m, err := outbox.FromEvent(event(t, erasure.EventErased, testenv.Member))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := p.Publish(ctx, []outbox.Message{m}); err != nil {
		t.Fatal(err)
	}
	f := &fakeEraser{done: true, seen: make(chan string, 1)}
	c, err := kafkax.NewConsumer(cfg, "borrowing-erasure-test", []string{erasure.Topic}, erasure.Handler(f, testenv.Logger()), testenv.Logger())
	if err != nil {
		t.Fatal(err)
	}
	errc := make(chan error, 1)
	go func() { errc <- c.Run(ctx) }()
	select {
	case id := <-f.seen:
		if id != testenv.Member {
			t.Fatalf("erased %s", id)
		}
	case <-ctx.Done():
		t.Fatal("erasure not consumed")
	}
	cancel()
	<-errc
}
