package kafkax

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/kafkax/kafkatest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
)

// TestSecureBroker connects to a real broker that only accepts TLS with SCRAM-SHA-512.
func TestSecureBroker(t *testing.T) {
	k := kafkatest.StartSecure(t)
	publish := func(k config.Kafka) error {
		cfg, err := FromConfig(k, "test")
		if err != nil {
			t.Fatal(err)
		}
		p, err := NewProducer(cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer p.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		return p.Publish(ctx, []outbox.Message{{ID: "1", Topic: "t.secure.v1", Key: "k", Value: []byte("ok")}})
	}
	if err := publish(k); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*config.Kafka){
		"wrong password": func(k *config.Kafka) { k.Password = "nope" },
		"no password":    func(k *config.Kafka) { k.Username, k.Password = "", "" },
		"clear":          func(k *config.Kafka) { k.TLS = config.TLS{} },
		"unknown CA":     func(k *config.Kafka) { k.TLS.CAFile = "" },
	} {
		bad := k
		change(&bad)
		if publish(bad) == nil {
			t.Errorf("%s: published", name)
		}
	}
	k.TLS.CAFile = "/nope"
	if _, err := FromConfig(k, "test"); err == nil {
		t.Error("missing CA accepted")
	}
}
