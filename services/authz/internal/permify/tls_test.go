package permify_test

import (
	"context"
	"net"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/tlsx"
	"github.com/Atelier-Epita/intranet/pkg/tlsx/tlstest"
	"github.com/Atelier-Epita/intranet/services/authz/internal/permify"
)

// TestDialTLS reaches an empty gRPC server: "unimplemented" proves that the handshake succeeded.
func TestDialTLS(t *testing.T) {
	f := tlstest.Issue(t, "127.0.0.1")
	creds, err := credentials.NewServerTLSFromFile(f.Cert, f.Key)
	if err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := grpc.NewServer(grpc.Creds(creds))
	go func() { _ = srv.Serve(l) }()
	t.Cleanup(srv.Stop)
	for name, c := range map[string]struct {
		tls  config.TLS
		want codes.Code
	}{
		"trusted":    {config.TLS{Enabled: true, CAFile: f.CA}, codes.Unimplemented},
		"unknown CA": {config.TLS{Enabled: true}, codes.Unavailable},
		"clear":      {config.TLS{}, codes.Unavailable},
	} {
		cfg, err := tlsx.Client(c.tls)
		if err != nil {
			t.Fatal(err)
		}
		pc, err := permify.Dial(permify.Config{Endpoint: l.Addr().String(), Tenant: "t1", APIKey: "k", TLS: cfg})
		if err != nil {
			t.Fatal(err)
		}
		if err := pc.EnsureTenant(context.Background()); status.Code(err) != c.want {
			t.Errorf("%s: %v", name, err)
		}
		_ = pc.Close()
	}
}
