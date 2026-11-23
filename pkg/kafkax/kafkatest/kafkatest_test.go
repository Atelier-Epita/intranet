package kafkatest

import (
	"context"
	"testing"

	"github.com/twmb/franz-go/pkg/kgo"
)

func TestStart(t *testing.T) {
	brokers := Start(t)
	if len(brokers) == 0 {
		t.Fatal("no broker")
	}
	c, err := kgo.NewClient(kgo.SeedBrokers(brokers...))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.Ping(context.Background()); err != nil {
		t.Fatalf("ping %v: %v", brokers, err)
	}
}
