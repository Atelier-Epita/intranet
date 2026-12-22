package consumer_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/pkg/kafkax/kafkatest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/apikeys"
	"github.com/Atelier-Epita/intranet/services/authz/internal/consumer"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
	"github.com/Atelier-Epita/intranet/services/authz/internal/testenv"
)

func eventMsg(t *testing.T, typ, subject string, data any) outbox.Message {
	ev, err := cloudevent.New(context.Background(), "test", typ, subject, data)
	if err != nil {
		t.Fatal(err)
	}
	m, _ := outbox.FromEvent(ev)
	return m
}

func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timeout waiting for %s", what)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func TestKafka(t *testing.T) {
	brokers := kafkatest.Start(t)
	e := testenv.New(t, "")
	ctx, cancel := context.WithCancel(testenv.Admin())
	defer cancel()
	cfg := kafkax.Config{Brokers: brokers, ClientID: "authz-test"}
	prod, err := kafkax.NewProducer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer prod.Close()

	// The outbox relay publishes API key events carrying data.key_id, keyed by the key ID.
	k, _, err := e.Keys.Create(ctx, principal.OwnerUser, "victim", apikeys.Input{Name: "k"})
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = outbox.NewRelay(e.Store.DB, prod, e.Log).Run(ctx) }()
	reader, err := kgo.NewClient(kgo.SeedBrokers(brokers...), kgo.ConsumeTopics("authz.apikey.v1"),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()), kgo.AllowAutoTopicCreation())
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	eventually(t, "authz.apikey.created", func() bool {
		pctx, pcancel := context.WithTimeout(ctx, time.Second)
		defer pcancel()
		found := false
		reader.PollFetches(pctx).EachRecord(func(r *kgo.Record) {
			var ev cloudevent.Event
			var d struct {
				KeyID string `json:"key_id"`
			}
			if json.Unmarshal(r.Value, &ev) == nil && ev.Decode(&d) == nil && d.KeyID == k.ID && string(r.Key) == k.ID {
				found = true
			}
		})
		return found
	})

	// Consumed: gateway sessions and member events.
	members := consumer.Lifecycle{Keys: e.Keys, Roles: e.Roles, Store: e.Store, MFA: e.MFA}
	cons, err := kafkax.NewConsumer(cfg, "authz-test-"+ids.New(), consumer.Topics,
		kafkax.Events("authz", e.Log, consumer.Handler(e.Store, members, e.Log)), e.Log)
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = cons.Run(ctx) }()
	if err := prod.Publish(ctx, []outbox.Message{
		eventMsg(t, consumer.SessionCreated, "s1", map[string]string{"user_id": "victim", "ip": "10.0.0.1", "user_agent": "Firefox"}),
	}); err != nil {
		t.Fatal(err)
	}
	eventually(t, "login ingestion", func() bool {
		ls, _ := e.Store.ListLogins(ctx, "victim", "", 10)
		return len(ls) == 1 && ls[0].IP == "10.0.0.1"
	})
	role, err := e.Roles.Create(ctx, roles.Input{Name: "Lab"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Roles.Assign(ctx, role.ID, []roles.Subject{{Kind: model.SubjectUser, ID: "victim"}}, model.SourceManual); err != nil {
		t.Fatal(err)
	}
	if err := e.Store.InsertFactor(ctx, model.Factor{ID: "f1", UserID: "victim", Kind: model.FactorTOTP}); err != nil {
		t.Fatal(err)
	}
	member := func(typ, what string, cond func(k model.APIKey) bool) {
		t.Helper()
		if err := prod.Publish(ctx, []outbox.Message{eventMsg(t, typ, "victim", map[string]string{})}); err != nil {
			t.Fatal(err)
		}
		eventually(t, what, func() bool {
			got, _, err := e.Store.Key(ctx, k.ID)
			return err == nil && cond(got)
		})
	}
	member(consumer.MemberDeleted, "suspension", func(k model.APIKey) bool { return k.Suspended })
	member(consumer.MemberRestored, "resumption", func(k model.APIKey) bool { return !k.Suspended })
	member(consumer.MemberDeleted, "second suspension", func(k model.APIKey) bool { return k.Suspended })
	// The erasure removes the suspension last.
	member(consumer.MemberErased, "erasure", func(k model.APIKey) bool { return k.RevokedAt != nil && !k.Suspended })
	ls, _ := e.Store.ListLogins(ctx, "victim", "", 10)
	as, _ := e.Store.FindAssignments(ctx, store.AssignmentFilter{SubjectKind: model.SubjectUser, SubjectID: "victim"})
	if n, _ := e.MFA.Count(ctx, "victim"); len(ls) != 0 || len(as) != 0 || n != 0 {
		t.Fatalf("left after the erasure: logins %+v, assignments %+v, %d factors", ls, as, n)
	}
}
