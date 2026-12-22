package service

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/kafkax/kafkatest"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

func testConfig(t *testing.T) config.Backend {
	signer, err := principal.NewSigner(base64.StdEncoding.EncodeToString(make([]byte, ed25519.SeedSize)))
	if err != nil {
		t.Fatal(err)
	}
	_, db := mongotest.Start(t)
	return config.Backend{
		Common:       config.Common{Service: "things", Env: config.EnvTest, HTTPAddr: "127.0.0.1:0", LogLevel: "error"},
		KafkaBrokers: []string{"127.0.0.1:1"}, PrincipalKey: signer.PublicKey(),
		MongoURI: mongotest.URI(t), MongoDatabase: db.Name(),
	}
}

// TestApp follows an event from the outbox to a consumer, through the relay and a real broker.
func TestApp(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cfg := testConfig(t)
	cfg.KafkaBrokers = kafkatest.Start(t)
	a, err := Start(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()

	get := func(path, token string) *httptest.ResponseRecorder {
		w, r := httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil)
		r.Header.Set(principal.Header, token)
		a.Server.Engine.ServeHTTP(w, r)
		return w
	}
	if w := get("/readyz", ""); !strings.Contains(w.Body.String(), `"mongo":"up"`) || !strings.Contains(w.Body.String(), `"kafka":"up"`) {
		t.Fatalf("readiness %s", w.Body)
	}
	a.Server.Engine.GET("/x", principal.RequireAuth())
	if w := get("/x", "forged"); w.Code != http.StatusUnauthorized {
		t.Fatalf("forged token: %d", w.Code)
	}

	st := docstore.New(a.Mongo, a.DB, "things")
	a.Every("things-job", time.Hour, "things done", func(ctx context.Context) (int, error) {
		return 1, st.TxEffects(ctx, func(context.Context) (docstore.Effects, error) {
			return docstore.Effects{Events: []docstore.Event{{Type: "things.thing.created", Subject: "T1"}}}, nil
		})
	})
	got := make(chan cloudevent.Event, 1)
	a.Consume("things-test", []string{"things.thing.v1"}, func(_ context.Context, ev cloudevent.Event) error {
		got <- ev
		return nil
	})
	boom := errors.New("boom")
	a.Go(func(ctx context.Context) error {
		select {
		case ev := <-got:
			if ev.Subject != "T1" || ev.ActorID != "things" {
				t.Errorf("event %+v", ev)
			}
		case <-ctx.Done():
			t.Error("event not consumed")
		}
		return boom
	})
	if err := a.Run(ctx); !errors.Is(err, boom) {
		t.Fatalf("a failing task must stop the service: %v", err)
	}
}

func TestStartErrors(t *testing.T) {
	for name, change := range map[string]func(*config.Backend){
		"principal key": func(c *config.Backend) { c.PrincipalKey = "nope" },
		"mongo":         func(c *config.Backend) { c.MongoURI = "nope" },
	} {
		cfg := testConfig(t)
		change(&cfg)
		if _, err := Start(context.Background(), cfg); err == nil {
			t.Errorf("invalid %s accepted", name)
		}
	}
}
