package telemetry

import (
	"context"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/config"
)

func TestSetup(t *testing.T) {
	shutdown, err := Setup(context.Background(), config.Common{Service: "t", Env: "test", OTLPEndpoint: "http://127.0.0.1:4317"})
	if err != nil {
		t.Fatal(err)
	}
	if err := shutdown(context.Background()); err != nil {
		t.Logf("shutdown: %v", err)
	}
}
