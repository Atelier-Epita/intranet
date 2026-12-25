package main

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	pkgconfig "github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/config"
)

func TestWarnInsecure(t *testing.T) {
	for _, c := range []struct {
		cfg  config.Config
		want bool
	}{
		{config.Config{ValkeyTLS: pkgconfig.TLS{Enabled: true}}, true},
		{config.Config{ValkeyTLS: pkgconfig.TLS{Enabled: true}, TrustedProxies: []string{"10.0.0.0/8"}}, false},
	} {
		var out bytes.Buffer
		warnInsecure(c.cfg, slog.New(slog.NewTextHandler(&out, nil)))
		if strings.Contains(out.String(), "TRUSTED_PROXIES") != c.want {
			t.Errorf("%v: %s", c.cfg.TrustedProxies, out.String())
		}
	}
}
