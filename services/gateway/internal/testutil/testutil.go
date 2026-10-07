// Package testutil provides fakes shared by the gateway tests: in-memory Valkey,
// fake authz RPC service and an in-memory Kafka publisher.
package testutil

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"connectrpc.com/connect"
	"github.com/alicebob/miniredis/v2"
	"github.com/valkey-io/valkey-go"

	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/gen/authz/v1/authzv1connect"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/kv"
)

// Log returns a discarding logger.
func Log() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// Valkey starts an in-memory Valkey and returns a connected client.
func Valkey(t testing.TB) (*kv.Client, *miniredis.Miniredis) {
	t.Helper()
	m := miniredis.RunT(t)
	c, err := valkey.NewClient(kv.ClientOption(kv.Options{Addr: m.Addr()}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	return kv.New(c), m
}

// Authz is a fake authz service.
type Authz struct {
	authzv1connect.UnimplementedAuthzServiceHandler
	mu sync.Mutex
	// Keys maps raw API keys to their metadata.
	Keys map[string]*authzv1.AuthenticateAPIKeyResponse
	// Permissions and CanAdminMode are returned by EffectivePermissions.
	Permissions  []string
	CanAdminMode bool
	// Fail makes every call return Unavailable.
	Fail atomic.Bool
	// KeyCalls counts AuthenticateAPIKey calls.
	KeyCalls atomic.Int32
	// LastToken is the last principal token received.
	LastToken string
}

// StartAuthz serves a fake authz and returns it with a client.
func StartAuthz(t testing.TB) (*Authz, authzv1connect.AuthzServiceClient) {
	t.Helper()
	a := &Authz{Keys: map[string]*authzv1.AuthenticateAPIKeyResponse{}}
	_, h := authzv1connect.NewAuthzServiceHandler(a)
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return a, authzv1connect.NewAuthzServiceClient(srv.Client(), srv.URL)
}

var errDown = errors.New("down")

// EffectivePermissions implements the RPC.
func (a *Authz) EffectivePermissions(_ context.Context, r *connect.Request[authzv1.EffectivePermissionsRequest]) (*connect.Response[authzv1.EffectivePermissionsResponse], error) {
	if a.Fail.Load() {
		return nil, connect.NewError(connect.CodeUnavailable, errDown)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.LastToken = r.Msg.GetPrincipalToken()
	return connect.NewResponse(&authzv1.EffectivePermissionsResponse{Permissions: a.Permissions, CanAdminMode: a.CanAdminMode}), nil
}

// AuthenticateAPIKey implements the RPC.
func (a *Authz) AuthenticateAPIKey(_ context.Context, r *connect.Request[authzv1.AuthenticateAPIKeyRequest]) (*connect.Response[authzv1.AuthenticateAPIKeyResponse], error) {
	a.KeyCalls.Add(1)
	if a.Fail.Load() {
		return nil, connect.NewError(connect.CodeUnavailable, errDown)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	k, ok := a.Keys[r.Msg.GetKey()]
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("unknown key"))
	}
	return connect.NewResponse(k), nil
}

// SetKey registers a key.
func (a *Authz) SetKey(raw string, k *authzv1.AuthenticateAPIKeyResponse) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.Keys[raw] = k
}

// Publisher records published messages.
type Publisher struct {
	mu   sync.Mutex
	msgs []outbox.Message
	// Err is returned by Publish when set.
	Err error
}

// Publish implements events.Publisher.
func (p *Publisher) Publish(_ context.Context, msgs []outbox.Message) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.Err != nil {
		return p.Err
	}
	p.msgs = append(p.msgs, msgs...)
	return nil
}

// Messages returns the messages published on topic.
func (p *Publisher) Messages(topic string) []outbox.Message {
	p.mu.Lock()
	defer p.mu.Unlock()
	var out []outbox.Message
	for _, m := range p.msgs {
		if m.Topic == topic {
			out = append(out, m)
		}
	}
	return out
}

// Recorder is an httptest.ResponseRecorder usable with httputil.ReverseProxy behind Gin.
type Recorder struct {
	*httptest.ResponseRecorder
}

// NewRecorder returns a Recorder.
func NewRecorder() *Recorder { return &Recorder{httptest.NewRecorder()} }

// CloseNotify implements http.CloseNotifier (required by Gin's writer).
func (Recorder) CloseNotify() <-chan bool { return make(chan bool) }
