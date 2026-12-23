package garagetest

import (
	"context"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/s3x"
)

func TestStart(t *testing.T) {
	cfg, bucket := Start(t)
	if err := s3x.New(cfg).Ping(bucket)(context.Background()); err != nil {
		t.Fatalf("ping: %v", err)
	}
	if other, _ := Start(t); other.Endpoint != cfg.Endpoint {
		t.Error("Start started a second container")
	}
}
