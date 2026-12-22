package indexer

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/pkg/kafkax/kafkatest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/search/internal/config"
	"github.com/Atelier-Epita/intranet/services/search/internal/index"
	"github.com/Atelier-Epita/intranet/services/search/internal/model"
	"github.com/Atelier-Epita/intranet/services/search/internal/sources"
	"github.com/Atelier-Epita/intranet/services/search/internal/testenv"
)

type signer struct{}

func (signer) Sign(principal.Principal) (string, error) { return "tok", nil }

// TestConsumerIntegration runs the Kafka consumer against OpenSearch: an event makes the indexer
// fetch the project from a fake projects service; a deletion removes it.
func TestConsumerIntegration(t *testing.T) {
	osURL := testenv.OpenSearch(t)
	brokers := kafkatest.Start(t)
	var gone atomic.Bool
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if gone.Load() {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(`{"id":"P1","site_id":"paris","name":"Char de carnaval","owner_id":"u1","unknown":{"x":1}}`))
	}))
	defer upstream.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	x, err := index.New([]string{osURL}, "search-consumer")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := x.Ensure(ctx); err != nil {
		t.Fatal(err)
	}
	log := testkit.Logger()
	h := &Handler{Store: x, Log: log, Fetcher: sources.New(config.Upstreams{Projects: upstream.URL}, signer{}, 10*time.Second)}
	consumer, err := kafkax.NewConsumer(kafkax.Config{Brokers: brokers, ClientID: "search-test"}, Group, Topics, kafkax.Events(model.Service, log, h.Handle), log)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { _ = consumer.Run(ctx); close(done) }()
	defer func() { cancel(); <-done }()
	producer, err := kafkax.NewProducer(kafkax.Config{Brokers: brokers, ClientID: "producer"})
	if err != nil {
		t.Fatal(err)
	}
	defer producer.Close()
	publish := func(typ string) {
		ev, err := cloudevent.New(ctx, "projects", typ, "P1", map[string]string{"id": "P1"})
		if err != nil {
			t.Fatal(err)
		}
		msg, _ := outbox.FromEvent(ev)
		if err := producer.Publish(ctx, []outbox.Message{msg}); err != nil {
			t.Fatal(err)
		}
	}
	find := func() int {
		_ = x.Refresh(ctx)
		filter := map[string]any{"term": map[string]any{"type": model.TypeProject}}
		p, err := x.Search(ctx, index.Query{Text: "carnaval", Filters: []any{filter}, Limit: 5})
		if err != nil {
			t.Fatal(err)
		}
		return len(p.Items)
	}
	wait := func(want int) {
		deadline := time.Now().Add(60 * time.Second)
		for find() != want {
			if time.Now().After(deadline) {
				t.Fatalf("index never reached %d results", want)
			}
			time.Sleep(300 * time.Millisecond)
		}
	}
	publish("projects.project.created")
	wait(1)
	gone.Store(true)
	time.Sleep(5 * time.Millisecond)
	publish("projects.project.deleted")
	wait(0)
}
