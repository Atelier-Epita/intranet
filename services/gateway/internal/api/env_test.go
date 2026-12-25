package api_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"

	pkgconfig "github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/api"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/apikey"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/config"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/events"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/kv"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/oidcauth"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/proxy"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/pubcache"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/ratelimit"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/session"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/testutil"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/testutil/fakeoidc"
)

const webOrigin = "http://localhost:3000"

// upstream records the last request it received.
type upstream struct {
	*httptest.Server
	mu    sync.Mutex
	last  *http.Request
	calls atomic.Int32
}

func (u *upstream) lastRequest() *http.Request {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.last
}

type env struct {
	t        *testing.T
	srv      *httpx.Server
	gw       *api.Gateway
	authz    *testutil.Authz
	pub      *testutil.Publisher
	valkey   *miniredis.Miniredis
	idp      *fakeoidc.Provider
	up       *upstream
	verifier *principal.Verifier
	cookie   string
	login    string // LoginCookie
}

func newEnv(t *testing.T, mutate func(*config.Config)) *env {
	t.Helper()
	store, m := testutil.Valkey(t)
	e := newEnvWith(t, mutate, store, &testutil.Publisher{})
	e.valkey = m
	return e
}

// newEnvWith builds a gateway on the given Valkey and Kafka publisher.
func newEnvWith(t *testing.T, mutate func(*config.Config), store *kv.Client, publisher events.Publisher) *env {
	t.Helper()
	idp := fakeoidc.New()
	t.Cleanup(idp.Close)
	up := &upstream{}
	up.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		up.mu.Lock()
		up.last = r.Clone(context.Background())
		up.mu.Unlock()
		up.calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	t.Cleanup(up.Close)

	routes, err := config.ParseRoutes("/v1/members=" + up.URL + ",/v1/public/settings=" + up.URL + ",/v1/devices=" + up.URL)
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		Common: pkgconfig.Common{Service: "gateway", Env: pkgconfig.EnvDevelopment},
		Routes: routes, UpstreamTimeout: 5 * time.Second,
		WebOrigins: []string{webOrigin}, WebURL: webOrigin, MaxBodyBytes: 1 << 20,
		DevLogin: true, DevUsername: "admin", DevPassword: "admin",
		OIDC: config.OIDC{IssuerURL: idp.URL, ClientID: "intranet", ClientSecret: "secret",
			RedirectURL: "http://gw.test/v1/auth/callback", PostLogoutRedirectURL: webOrigin + "/",
			Scopes: []string{"openid", "profile", "email"}},
		StepUpACR:   "passkey",
		SessionIdle: time.Hour, SessionAbsolute: 12 * time.Hour, FlowTTL: 10 * time.Minute,
		APIKeyCacheTTL: time.Minute, PublicCacheTTL: 30 * time.Second, PublicCacheBytes: 1 << 20,
		RateLimits: config.RateLimits{Enabled: true, Window: time.Minute, Auth: 1000, Public: 1000,
			Anonymous: 1000, Authenticated: 1000, AuthFailures: 3},
	}
	if mutate != nil {
		mutate(&cfg)
	}
	_, seed, _ := ed25519.GenerateKey(rand.Reader)
	signer, err := principal.NewSigner(base64.StdEncoding.EncodeToString(seed.Seed()))
	if err != nil {
		t.Fatal(err)
	}
	verifier, _ := principal.NewVerifier(signer.PublicKey())
	fake, rpc := testutil.StartAuthz(t)
	pub, _ := publisher.(*testutil.Publisher)
	log := testkit.Logger()
	async := events.NewAsync(publisher, 100, log)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { _ = async.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })

	gw := &api.Gateway{
		Cfg: cfg, Sessions: session.NewStore(store, cfg.SessionIdle, cfg.SessionAbsolute), Signer: signer,
		Authz: rpc, APIKeys: apikey.New(rpc, store, cfg.APIKeyCacheTTL, log),
		Limiter: ratelimit.New(store, cfg.RateLimits, log),
		Cache:   pubcache.New(store, cfg.PublicCacheTTL, cfg.PublicCacheBytes, log),
		Proxy:   proxy.New(cfg.Routes, cfg.UpstreamTimeout, log), Events: async, Log: log,
	}
	if cfg.OIDC.Enabled() {
		gw.OIDC = oidcauth.New(cfg.OIDC, nil)
	}
	srv := httpx.New(cfg.Common, log)
	gw.Register(srv.Engine)
	return &env{t: t, srv: srv, gw: gw, authz: fake, pub: pub, idp: idp, up: up, verifier: verifier}
}

// do sends a request with the current session cookie and tracks Set-Cookie.
func (e *env) do(method, target, body string, h map[string]string) *testutil.Recorder {
	e.t.Helper()
	return e.send("192.0.2.10", method, target, body, h)
}

// doFrom sends a request without body from the address of a peer.
func (e *env) doFrom(peer, method, target string, h map[string]string) *testutil.Recorder {
	e.t.Helper()
	return e.send(peer, method, target, "", h)
}

func (e *env) send(peer, method, target, body string, h map[string]string) *testutil.Recorder {
	e.t.Helper()
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	r := httptest.NewRequest(method, target, rd)
	r.RemoteAddr = peer + ":1234"
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	if method != http.MethodGet && method != http.MethodHead {
		r.Header.Set("Origin", webOrigin)
	}
	if e.cookie != "" {
		r.AddCookie(&http.Cookie{Name: api.CookieName, Value: e.cookie})
	}
	if e.login != "" {
		r.AddCookie(&http.Cookie{Name: api.LoginCookie, Value: e.login})
	}
	for k, v := range h {
		if v == "" {
			r.Header.Del(k)
			continue
		}
		r.Header.Set(k, v)
	}
	w := testutil.NewRecorder()
	e.srv.Engine.ServeHTTP(w, r)
	for _, c := range w.Result().Cookies() {
		if c.Name == api.LoginCookie {
			e.login = c.Value
		}
		if c.Name == api.CookieName {
			e.cookie = c.Value
			if c.MaxAge < 0 {
				e.cookie = ""
			}
		}
	}
	return w
}

func (e *env) devLogin() {
	e.t.Helper()
	if w := e.do(http.MethodPost, "/v1/auth/dev-login", `{"username":"admin","password":"admin"}`, nil); w.Code != http.StatusNoContent {
		e.t.Fatalf("dev login: %d %s", w.Code, w.Body)
	}
}

// upstreamPrincipal verifies the principal forwarded on the last proxied request.
func (e *env) upstreamPrincipal() principal.Principal {
	e.t.Helper()
	p, err := e.verifier.Verify(e.up.lastRequest().Header.Get(principal.Header))
	if err != nil {
		e.t.Fatalf("forwarded principal: %v", err)
	}
	return p
}

// waitMessages waits until n messages were published on topic.
func (e *env) waitMessages(topic string, n int) []map[string]any {
	e.t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for len(e.pub.Messages(topic)) < n && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	msgs := e.pub.Messages(topic)
	if len(msgs) < n {
		e.t.Fatalf("%s: %d messages, want %d", topic, len(msgs), n)
	}
	out := make([]map[string]any, len(msgs))
	for i, m := range msgs {
		_ = json.Unmarshal(m.Value, &out[i])
	}
	return out
}

func decode[T any](t *testing.T, w *testutil.Recorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %s: %v", w.Body, err)
	}
	return v
}
