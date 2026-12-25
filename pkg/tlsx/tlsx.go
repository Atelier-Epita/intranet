// Package tlsx builds the TLS client settings of the internal connections.
package tlsx

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net/http"
	"os"

	"github.com/Atelier-Epita/intranet/pkg/config"
)

// addCA adds the PEM certificates of file to pool.
func addCA(pool *x509.CertPool, file string) error {
	pem, err := os.ReadFile(file) //nolint:gosec // path from the deployment settings
	if err != nil {
		return fmt.Errorf("tlsx: %w", err)
	}
	if !pool.AppendCertsFromPEM(pem) {
		return fmt.Errorf("tlsx: no certificate in %s", file)
	}
	return nil
}

// Client returns the TLS client configuration of t, nil when TLS is disabled.
func Client(t config.TLS) (*tls.Config, error) {
	if !t.Enabled {
		return nil, nil
	}
	c := &tls.Config{MinVersion: tls.VersionTLS12, ServerName: t.ServerName}
	if t.CAFile != "" {
		c.RootCAs = x509.NewCertPool()
		if err := addCA(c.RootCAs, t.CAFile); err != nil {
			return nil, err
		}
	}
	if t.CertFile != "" {
		cert, err := tls.LoadX509KeyPair(t.CertFile, t.KeyFile)
		if err != nil {
			return nil, fmt.Errorf("tlsx: client certificate: %w", err)
		}
		c.Certificates = []tls.Certificate{cert}
	}
	return c, nil
}

// TrustCA makes http.DefaultTransport, used by the calls between services, trust the authorities of file
// next to the system ones. Call it at startup, before any request.
func TrustCA(file string) error {
	if file == "" {
		return nil
	}
	tr, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return errors.New("tlsx: unexpected default transport")
	}
	pool, err := x509.SystemCertPool()
	if err != nil {
		return fmt.Errorf("tlsx: system authorities: %w", err)
	}
	if err := addCA(pool, file); err != nil {
		return err
	}
	tr.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: pool}
	return nil
}
