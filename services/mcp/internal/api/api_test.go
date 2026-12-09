package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/mcp/internal/auth"
	mcpconfig "github.com/Atelier-Epita/intranet/services/mcp/internal/config"
	"github.com/Atelier-Epita/intranet/services/mcp/internal/gateway"
	"github.com/Atelier-Epita/intranet/services/mcp/internal/openapi"
	"github.com/Atelier-Epita/intranet/services/mcp/internal/tools"
)

const apiKey = "atl_ab12_secretsecretsecret"

type env struct {
	srv  *httpx.Server
	seen chan *http.Request
}

func newEnv(t *testing.T, issuer string) *env {
	t.Helper()
	e := &env{seen: make(chan *http.Request, 10)}
	gw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		e.seen <- r
		if r.Header.Get("Authorization") != "Bearer "+apiKey {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[{"type":"item","id":"1","title":"Perceuse","subtitle":""}]}`))
	}))
	t.Cleanup(gw.Close)
	cfg := mcpconfig.Config{
		Common: config.Common{Service: "mcp", Env: config.EnvTest}, ResourceURL: "https://mcp.example.org/mcp",
		IssuerURL: issuer, Scopes: []string{"mcp"}, AllowedOrigins: []string{"https://claude.ai"}, DocsURL: "https://docs/mcp",
	}
	cat, err := openapi.Load()
	if err != nil {
		t.Fatal(err)
	}
	client := gateway.New(gw.URL, time.Second)
	s := mcp.NewServer(&mcp.Implementation{Name: "t", Version: "1"}, nil)
	tools.Register(s, tools.Deps{Gateway: client, Catalog: cat, WebURL: "https://web", MaxBytes: 4000, DefaultLimit: 10})
	e.srv = httpx.New(cfg.Common, slog.New(slog.DiscardHandler))
	v := auth.New(auth.Options{IssuerURL: issuer, Gateway: client, CacheTTL: time.Minute})
	(&Handler{Cfg: cfg, Server: s, Verify: v.Verify}).Register(e.srv.Engine)
	return e
}

func (e *env) rpc(t *testing.T, token, origin, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Accept", "application/json, text/event-stream")
	r.Header.Set("Mcp-Protocol-Version", "2025-11-25")
	r.Header.Set("X-Forwarded-For", "6.6.6.6")
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	w := httptest.NewRecorder()
	e.srv.Engine.ServeHTTP(w, r)
	return w
}

func TestProtectedResourceMetadata(t *testing.T) {
	e := newEnv(t, "https://auth.example.org/realms/atelier")
	for _, p := range []string{"/.well-known/oauth-protected-resource", "/.well-known/oauth-protected-resource/mcp"} {
		w := httptest.NewRecorder()
		e.srv.Engine.ServeHTTP(w, httptest.NewRequest(http.MethodGet, p, nil))
		var m map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil || w.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", p, w.Code, w.Body)
		}
		if m["resource"] != "https://mcp.example.org/mcp" || m["authorization_servers"].([]any)[0] != "https://auth.example.org/realms/atelier" ||
			m["resource_documentation"] != "https://docs/mcp" {
			t.Errorf("%s: %v", p, m)
		}
	}
}

func TestUnauthenticatedChallenge(t *testing.T) {
	w := newEnv(t, "https://auth.example.org/realms/atelier").rpc(t, "", "", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	h := w.Header().Get("WWW-Authenticate")
	if w.Code != http.StatusUnauthorized ||
		!strings.Contains(h, `resource_metadata="https://mcp.example.org/.well-known/oauth-protected-resource/mcp"`) ||
		!strings.Contains(h, `scope="mcp"`) {
		t.Errorf("%d %q", w.Code, h)
	}
	w = newEnv(t, "").rpc(t, "nope", "", `{}`)
	if h := w.Header().Get("WWW-Authenticate"); w.Code != http.StatusUnauthorized || strings.Contains(h, "scope=") {
		t.Errorf("without OAuth: %d %q", w.Code, h)
	}
}

func TestOriginCheck(t *testing.T) {
	e := newEnv(t, "")
	if w := e.rpc(t, apiKey, "https://evil.example", `{}`); w.Code != http.StatusForbidden {
		t.Errorf("evil origin: %d", w.Code)
	}
	if w := e.rpc(t, apiKey, "https://CLAUDE.ai", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`); w.Code != http.StatusOK {
		t.Errorf("allowed origin: %d %s", w.Code, w.Body)
	}
}

func TestToolsOverHTTP(t *testing.T) {
	e := newEnv(t, "")
	w := e.rpc(t, apiKey, "", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	var list struct {
		Result struct {
			Tools []struct{ Name string } `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil || len(list.Result.Tools) != 10 {
		t.Fatalf("tools/list: %d %s", w.Code, w.Body)
	}
	if probe := <-e.seen; probe.URL.Path != "/v1/authz/me/permissions" {
		t.Errorf("probe = %s", probe.URL.Path)
	}
	w = e.rpc(t, apiKey, "", `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"search","arguments":{"q":"perceuse"}}}`)
	if !strings.Contains(w.Body.String(), `{\"items\":[{\"id\":\"1\",\"title\":\"Perceuse\",\"type\":\"item\"}]}`) {
		t.Errorf("tools/call: %s", w.Body)
	}
	call := <-e.seen
	if call.URL.Path != "/v1/search" || call.Header.Get("X-Forwarded-For") != "192.0.2.1" || call.Header.Get("X-Request-Id") == "" {
		t.Errorf("forwarded = %s %v", call.URL, call.Header)
	}
}
