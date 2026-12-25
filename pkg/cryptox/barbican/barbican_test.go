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

func TestLoadDecryptOnly(t *testing.T) {
	const former, active = "ZGV2LW9ubHkta2V5LWVuY3J5cHRpb24ta2V5LTMyYiE=", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	old, err := cryptox.NewAESKEKFromBase64(former)
	if err != nil {
		t.Fatal(err)
	}
	wrapped, err := old.Wrap([]byte("dek"))
	if err != nil {
		t.Fatal(err)
	}
	k, err := Load(context.Background(), cryptox.KEKSettings{Source: "env", EnvKey: active, Decrypt: former})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := k.UnwrapWith(old.ID(), wrapped); err != nil || string(got) != "dek" || k.ID() == old.ID() {
		t.Fatalf("former KEK: %q %v", got, err)
	}
	if _, err := Load(context.Background(), cryptox.KEKSettings{Source: "env", EnvKey: active, Decrypt: "bad"}); err == nil {
		t.Fatal("bad decrypt-only KEK accepted")
	}
}
