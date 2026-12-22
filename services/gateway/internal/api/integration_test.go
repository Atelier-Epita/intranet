package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/pkg/kafkax/kafkatest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/api"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/apikey"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/testutil"
)

// TestIntegration runs the gateway against a real Valkey and Kafka.
func TestIntegration(t *testing.T) {
	store := testutil.RealValkey(t)
	brokers := kafkatest.Start(t)
	kcfg := kafkax.Config{Brokers: brokers, ClientID: "gateway-test"}
	producer, err := kafkax.NewProducer(kcfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(producer.Close)
	e := newEnvWith(t, nil, store, producer)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Sessions and rate limits on real Valkey.
	e.devLogin()
	if w := e.do(http.MethodGet, "/v1/auth/me", "", nil); w.Code != http.StatusOK {
		t.Fatalf("me: %d", w.Code)
	}
	if w := e.do(http.MethodGet, "/v1/public/settings", "", nil); w.Code != http.StatusOK {
		t.Fatalf("public: %d", w.Code)
	}

	// API key cache invalidated by an authz.apikey.v1 event.
	key := "atl_it01_" + ids.New()
	e.authz.SetKey(key, &authzv1.AuthenticateAPIKeyResponse{KeyId: "01IT" + ids.New(), OwnerKind: "user", OwnerId: "u1"})
	keyID := e.authz.Keys[key].KeyId
	bearer := map[string]string{"Authorization": "Bearer " + key}
	for range 2 {
		if w := e.do(http.MethodGet, "/v1/members/x", "", bearer); w.Code != http.StatusOK {
			t.Fatalf("api key: %d", w.Code)
		}
	}
	if e.authz.KeyCalls.Load() != 1 {
		t.Fatalf("api key not cached: %d calls", e.authz.KeyCalls.Load())
	}
	cons, err := kafkax.NewConsumer(kcfg, "gateway-test-"+ids.New(), []string{apikey.Topic}, kafkax.Events("gateway", testkit.Logger(), e.gw.APIKeys.HandleEvent), testkit.Logger())
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = cons.Run(ctx) }()
	ev, _ := cloudevent.New(ctx, "authz", "authz.apikey.revoked", keyID, map[string]string{"key_id": keyID})
	msg, _ := outbox.FromEvent(ev)
	if err := producer.Publish(ctx, []outbox.Message{msg}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(60 * time.Second)
	for e.authz.KeyCalls.Load() < 2 {
		if time.Now().After(deadline) {
			t.Fatal("cache never invalidated")
		}
		time.Sleep(200 * time.Millisecond)
		e.do(http.MethodGet, "/v1/members/x", "", bearer)
	}

	// Session events and audit records reach Kafka.
	cl, err := kgo.NewClient(kgo.SeedBrokers(brokers...), kgo.ConsumeTopics("gateway.session.v1", audit.Topic),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()))
	if err != nil {
		t.Fatal(err)
	}
	defer cl.Close()
	var sessionOK, auditOK bool
	pollCtx, stop := context.WithTimeout(ctx, 60*time.Second)
	defer stop()
	for (!sessionOK || !auditOK) && pollCtx.Err() == nil {
		cl.PollFetches(pollCtx).EachRecord(func(r *kgo.Record) {
			var m map[string]any
			_ = json.Unmarshal(r.Value, &m)
			if m["type"] == "gateway.session.created" && m["subject"] == api.DevUserID {
				sessionOK = true
			}
			if refs, _ := m["refs"].(map[string]any); m["action"] == "gateway.apikey.request" && refs["key_id"] == keyID {
				auditOK = true
			}
		})
	}
	if !sessionOK || !auditOK {
		t.Fatalf("kafka: session=%v audit=%v", sessionOK, auditOK)
	}
}
