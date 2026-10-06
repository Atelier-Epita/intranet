package history_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/pkg/kafkax/kafkatest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/services/members/internal/history"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
	"github.com/Atelier-Epita/intranet/services/members/internal/testenv"
)

func assignment(t *testing.T, typ string, data any) []byte {
	t.Helper()
	ev, err := cloudevent.New(context.Background(), "authz", typ, "a1", data)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(ev)
	return b
}

func TestHandler(t *testing.T) {
	e := testenv.New(t)
	ctx := context.Background()
	h := history.Handler(e.Store.RoleHistory, testenv.Logger())
	valid := assignment(t, "authz.assignment.created", map[string]any{
		"role_id": "r1", "role_name": "Bureau", "subject_kind": "user", "subject_id": "m1", "extra": map[string]int{"x": 1},
	})
	for _, v := range [][]byte{
		valid, valid, []byte("{"),
		assignment(t, "authz.role.created", map[string]any{}),
		assignment(t, "authz.assignment.created", map[string]any{"role_id": "r1", "subject_kind": "api_key", "subject_id": "k"}),
		assignment(t, "authz.assignment.created", map[string]any{"subject_id": "m1"}),
		assignment(t, "authz.assignment.deleted", map[string]any{"role_id": "r1", "role_name": "Bureau", "subject_kind": "user", "subject_id": "m1", "project_id": "p1"}),
	} {
		if err := h(ctx, &kgo.Record{Value: v}); err != nil {
			t.Fatal(err)
		}
	}
	n, _ := e.Store.RoleHistory.CountDocuments(ctx, bson.D{{Key: "member_id", Value: "m1"}})
	if n != 2 {
		t.Fatalf("projections: %d", n)
	}
	es, _ := e.History.History(ctx, "m1", nil, 10)
	if len(es) != 2 || (es[0].Kind != "role_unassigned" && es[1].Kind != "role_unassigned") {
		t.Fatalf("history: %+v", es)
	}
}

func TestKafka(t *testing.T) {
	brokers := kafkatest.Start(t)
	e := testenv.New(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cfg := kafkax.Config{Brokers: brokers, ClientID: "members-test"}
	prod, err := kafkax.NewProducer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer prod.Close()

	// Outbox relay publishes member events and audit records.
	res, err := e.Members.Create(testenv.As("admin"), member.Input{FirstName: "Kafka", LastName: "Test"})
	if err != nil || res.Member == nil {
		t.Fatal(err)
	}
	if n, err := outbox.NewRelay(e.Store.DB, prod, testenv.Logger()).Flush(ctx); err != nil || n < 2 {
		t.Fatalf("relay: %d %v", n, err)
	}
	reader, _ := kgo.NewClient(kgo.SeedBrokers(brokers...), kgo.ConsumeTopics("members.member.v1"),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()))
	defer reader.Close()
	found := false
	for !found && ctx.Err() == nil {
		reader.PollFetches(ctx).EachRecord(func(r *kgo.Record) {
			var ev cloudevent.Event
			_ = json.Unmarshal(r.Value, &ev)
			found = found || (ev.Subject == res.Member.ID && ev.Type == member.EventCreated)
		})
	}
	if !found {
		t.Fatal("member event not published")
	}

	// Consumer projects role assignments.
	memberID := ids.New()
	payload := assignment(t, "authz.assignment.created", map[string]any{
		"role_id": "r1", "role_name": "Membre", "subject_kind": "user", "subject_id": memberID})
	if err := prod.Publish(ctx, []outbox.Message{{ID: ids.New(), Topic: history.AssignmentTopic, Key: memberID, Value: payload}}); err != nil {
		t.Fatal(err)
	}
	cons, err := kafkax.NewConsumer(cfg, "members-test-"+ids.New(), []string{history.AssignmentTopic},
		history.Handler(e.Store.RoleHistory, testenv.Logger()), testenv.Logger())
	if err != nil {
		t.Fatal(err)
	}
	cctx, stop := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- cons.Run(cctx) }()
	for ctx.Err() == nil {
		if n, _ := e.Store.RoleHistory.CountDocuments(ctx, bson.D{{Key: "member_id", Value: memberID}}); n == 1 {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	stop()
	<-done
	if ctx.Err() != nil {
		t.Fatal("assignment not projected")
	}
}
