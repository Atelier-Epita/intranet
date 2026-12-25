package api_test

import (
	"net/http"
	"testing"
)

// TestClientAddress: the edge proxy (10.0.0.1) and the web server (10.1.0.5) forward the address of the
// visitor; nobody else can choose it.
func TestClientAddress(t *testing.T) {
	e := newEnv(t, nil)
	if err := e.srv.TrustProxies([]string{"10.0.0.0/24", "10.1.0.0/16"}); err != nil {
		t.Fatal(err)
	}
	e.devLogin()
	for name, c := range map[string]struct{ peer, forwarded, want string }{
		"through the edge":              {"10.0.0.1", "203.0.113.7", "203.0.113.7"},
		"spoofed through the edge":      {"10.0.0.1", "1.1.1.1, 203.0.113.7", "203.0.113.7"},
		"page rendered by the web":      {"10.1.0.5", "203.0.113.7, 10.0.0.1", "203.0.113.7"},
		"spoofed on a page":             {"10.1.0.5", "1.1.1.1, 203.0.113.7, 10.0.0.1", "203.0.113.7"},
		"web without a visitor":         {"10.1.0.5", "", "10.1.0.5"},
		"outsider reaching the gateway": {"198.51.100.4", "203.0.113.7", "198.51.100.4"},
	} {
		w := e.doFrom(c.peer, http.MethodGet, "/v1/members", map[string]string{"X-Forwarded-For": c.forwarded, "X-Real-Ip": "9.9.9.9"})
		if w.Code != http.StatusOK {
			t.Fatalf("%s: %d", name, w.Code)
		}
		if p := e.upstreamPrincipal(); p.IP != c.want {
			t.Errorf("%s: %s, want %s", name, p.IP, c.want)
		}
		if got := e.up.lastRequest().Header.Get("X-Forwarded-For"); got != c.want {
			t.Errorf("%s: forwarded %q", name, got)
		}
	}
}
