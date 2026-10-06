package barbican

import (
	"context"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/cryptox"
)

func TestLoadEnv(t *testing.T) {
	k, err := Load(context.Background(), cryptox.KEKSettings{Source: "env", EnvKey: "ZGV2LW9ubHkta2V5LWVuY3J5cHRpb24ta2V5LTMyYiE="})
	if err != nil || k.ID() == "" {
		t.Fatalf("env KEK: %v", err)
	}
	if _, err := Load(context.Background(), cryptox.KEKSettings{Source: "barbican", BarbicanAuthURL: "http://127.0.0.1:1"}); err == nil {
		t.Fatal("unreachable barbican must fail")
	}
}
