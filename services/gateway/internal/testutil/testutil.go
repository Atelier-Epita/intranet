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
	// StepUp configures the step-up RPCs.
	StepUp StepUp
}

// StepUp is the second factor state of the fake authz: a user with TOTP and/or WebAuthn accepts
// Code or ChallengeID; Locked rejects every verification.
type StepUp struct {
	TOTP, WebAuthn, Locked bool
	Code, ChallengeID      string
	// LastUser is the user ID of the last step-up call.
	LastUser string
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

// StepUpChallenge implements the RPC.
func (a *Authz) StepUpChallenge(_ context.Context, r *connect.Request[authzv1.StepUpChallengeRequest]) (*connect.Response[authzv1.StepUpChallengeResponse], error) {
	if a.Fail.Load() {
		return nil, connect.NewError(connect.CodeUnavailable, errDown)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.LastToken, a.StepUp.LastUser = r.Msg.GetPrincipalToken(), r.Msg.GetUserId()
	res := &authzv1.StepUpChallengeResponse{HasFactors: a.StepUp.TOTP || a.StepUp.WebAuthn, Totp: a.StepUp.TOTP}
	if a.StepUp.WebAuthn {
		res.WebauthnChallengeId, res.WebauthnOptionsJson = a.StepUp.ChallengeID, `{"challenge":"abc"}`
	}
	return connect.NewResponse(res), nil
}

// StepUpVerify implements the RPC.
func (a *Authz) StepUpVerify(_ context.Context, r *connect.Request[authzv1.StepUpVerifyRequest]) (*connect.Response[authzv1.StepUpVerifyResponse], error) {
	if a.Fail.Load() {
		return nil, connect.NewError(connect.CodeUnavailable, errDown)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	m, s := r.Msg, a.StepUp
	a.LastToken, a.StepUp.LastUser = m.GetPrincipalToken(), m.GetUserId()
	switch {
	case s.Locked:
		return nil, connect.NewError(connect.CodeResourceExhausted, errors.New("locked"))
	case !s.TOTP && !s.WebAuthn:
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("no factor"))
	}
	ok := (m.GetKind() == "totp" && s.TOTP && m.GetCode() == s.Code) ||
		(m.GetKind() == "webauthn" && s.WebAuthn && m.GetChallengeId() == s.ChallengeID && m.GetCredentialJson() != "")
	return connect.NewResponse(&authzv1.StepUpVerifyResponse{Ok: ok}), nil
}

// SetStepUp replaces the second factor state.
func (a *Authz) SetStepUp(s StepUp) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.StepUp = s
}

// StepUpState returns the second factor state and the last token received.
func (a *Authz) StepUpState() (StepUp, string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.StepUp, a.LastToken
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
