package kv_test

import (
	"context"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/pkg/tlsx"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/kv"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/testutil"
)

// TestSecureValkey connects to a real Valkey that only accepts TLS with a password.
func TestSecureValkey(t *testing.T) {
	addr, password, settings := testutil.SecureValkey(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for name, c := range map[string]struct {
		password string
		tls      config.TLS
		ok       bool
	}{
		"secure":         {password, settings, true},
		"wrong password": {"nope", settings, false},
		"no password":    {"", settings, false},
		"clear":          {password, config.TLS{}, false},
		"unknown CA":     {password, config.TLS{Enabled: true}, false},
	} {
		cfg, err := tlsx.Client(c.tls)
		if err != nil {
			t.Fatal(err)
		}
		k := kv.Connect(ctx, kv.Options{Addr: addr, Password: c.password, TLS: cfg}, testkit.Logger())
		cl, err := k.Get()
		if err == nil {
			err = cl.Do(ctx, cl.B().Set().Key("k").Value("v").Build()).Error()
		}
		if (err == nil) != c.ok {
			t.Errorf("%s: %v", name, err)
		}
		k.Close()
	}
}
