package tlsx

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/tlsx/tlstest"
)

func TestClient(t *testing.T) {
	f := tlstest.Issue(t, "db")
	if c, err := Client(config.TLS{}); c != nil || err != nil {
		t.Fatalf("disabled: %v %v", c, err)
	}
	c, err := Client(config.TLS{Enabled: true, CAFile: f.CA, ServerName: "db", CertFile: f.Cert, KeyFile: f.Key})
	if err != nil || c.RootCAs == nil || c.ServerName != "db" || len(c.Certificates) != 1 || c.InsecureSkipVerify {
		t.Fatalf("%+v %v", c, err)
	}
	for name, bad := range map[string]config.TLS{
		"missing CA":  {Enabled: true, CAFile: "/nope"},
		"not a CA":    {Enabled: true, CAFile: f.Key},
		"certificate": {Enabled: true, CertFile: f.Cert, KeyFile: f.CA},
	} {
		if _, err := Client(bad); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestTrustCA(t *testing.T) {
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	http.DefaultTransport = old.(*http.Transport).Clone()

	f := tlstest.Issue(t, "127.0.0.1")
	cert, err := tls.LoadX509KeyPair(f.Cert, f.Key)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{cert}}
	srv.StartTLS()
	defer srv.Close()
	get := func() error {
		res, err := (&http.Client{}).Get(srv.URL)
		if err == nil {
			_ = res.Body.Close()
		}
		return err
	}
	if TrustCA("") != nil || get() == nil {
		t.Fatal("unknown authority accepted")
	}
	http.DefaultTransport = old.(*http.Transport).Clone()
	if err := TrustCA(f.CA); err != nil {
		t.Fatal(err)
	}
	if err := get(); err != nil {
		t.Fatal(err)
	}
	if TrustCA("/nope") == nil {
		t.Fatal("missing file accepted")
	}
}
