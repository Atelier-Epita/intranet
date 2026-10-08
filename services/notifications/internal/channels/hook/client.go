// Package hook delivers notifications to Discord webhooks and signed generic webhooks.
package hook

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"

	"github.com/Atelier-Epita/intranet/services/notifications/internal/delivery"
)

// ErrForbiddenAddress is returned when a webhook resolves to a private or local address.
var ErrForbiddenAddress = errors.New("hook: forbidden destination address")

// NewHTTPClient returns a client with a timeout that never follows redirects and, unless
// allowPrivate, refuses loopback, private, link-local and unspecified destinations (SSRF).
func NewHTTPClient(timeout time.Duration, allowPrivate bool) *http.Client {
	d := &net.Dialer{Timeout: timeout}
	if !allowPrivate {
		d.Control = func(_, address string, _ syscall.RawConn) error {
			ap, err := netip.ParseAddrPort(address)
			if err != nil || Forbidden(ap.Addr()) {
				return ErrForbiddenAddress
			}
			return nil
		}
	}
	tr := &http.Transport{DialContext: d.DialContext, TLSHandshakeTimeout: timeout, ResponseHeaderTimeout: timeout,
		MaxIdleConnsPerHost: 2, Proxy: nil}
	return &http.Client{Timeout: timeout, Transport: tr,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

// Forbidden reports whether a is not a public unicast address.
func Forbidden(a netip.Addr) bool {
	a = a.Unmap()
	return !a.IsValid() || a.IsLoopback() || a.IsPrivate() || a.IsLinkLocalUnicast() || a.IsLinkLocalMulticast() ||
		a.IsUnspecified() || a.IsMulticast() || a.IsInterfaceLocalMulticast() ||
		netip.MustParsePrefix("100.64.0.0/10").Contains(a)
}

// post sends body and classifies the answer: 2xx → nil, 408/429/5xx and network errors →
// transient, other statuses → permanent. It returns the short status class ("http_204").
func post(ctx context.Context, hc *http.Client, url, contentType string, body []byte, header http.Header) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "invalid_url", delivery.Permanent("invalid_url")
	}
	for k, vs := range header {
		req.Header[k] = vs
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("User-Agent", "atelier-notifications/1")
	res, err := hc.Do(req)
	if err != nil {
		if errors.Is(err, ErrForbiddenAddress) {
			return "forbidden_address", delivery.Permanent("forbidden_address")
		}
		return "network_error", delivery.Transient("network_error")
	}
	defer func() { _ = res.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 64<<10))
	status := fmt.Sprintf("http_%d", res.StatusCode)
	switch s := res.StatusCode; {
	case s >= 200 && s < 300:
		return status, nil
	case s == http.StatusRequestTimeout || s == http.StatusTooManyRequests || s >= 500:
		return status, delivery.Transient(status)
	}
	return status, delivery.Permanent(status)
}
