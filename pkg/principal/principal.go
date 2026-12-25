// Package principal carries the authenticated identity between the gateway and services.
//
// The gateway authenticates the caller and forwards a short-lived Ed25519-signed
// token in the X-Atl-Principal header. Services verify it and never trust any
// other client-provided identity header. A service signs its own calls with its own
// key, which only proves its own identity: see Verifier.
package principal

import (
	"context"
	"time"
)

// Header carries the signed principal token.
const Header = "X-Atl-Principal"

// Kind is the type of authenticated caller.
type Kind string

// Principal kinds.
const (
	KindAnonymous Kind = "anonymous"
	KindUser      Kind = "user"
	KindAPIKey    Kind = "api_key"
	KindService   Kind = "service"
	// KindDelegated is a user a service reads for in their absence, without step-up nor admin mode (see
	// Delegated). Only the authz lookups accept it.
	KindDelegated Kind = "delegated"
)

// OwnerKind is the type of an API key owner.
type OwnerKind string

// API key owner kinds.
const (
	OwnerUser    OwnerKind = "user"
	OwnerProject OwnerKind = "project"
	// OwnerDevice keys authenticate device agents; they are issued by the devices service only.
	OwnerDevice OwnerKind = "device"
)

// Principal is the authenticated caller of a request.
type Principal struct {
	ID        string    `json:"sub"`
	Kind      Kind      `json:"kind"`
	OwnerKind OwnerKind `json:"owk,omitempty"`
	OwnerID   string    `json:"owid,omitempty"`
	AdminMode bool      `json:"adm,omitempty"`
	// Bearer marks a user authenticated by a bearer token (OAuth access token of an MCP connector) and
	// not by a browser session. Tokens signed before this field read as sessions.
	Bearer    bool      `json:"bearer,omitempty"`
	ACR       string    `json:"acr,omitempty"`
	AuthTime  time.Time `json:"auth_time,omitzero"`
	IP        string    `json:"ip,omitempty"`
	RequestID string    `json:"rid,omitempty"`
	// Delegate is the service acting for the user of a delegated principal.
	Delegate string `json:"dlg,omitempty"`
}

// Delegated returns the principal with which service asks authz what a user may read.
func Delegated(service, userID, requestID string) Principal {
	return Principal{ID: userID, Kind: KindDelegated, Delegate: service, RequestID: requestID}
}

// Anonymous returns an unauthenticated principal.
func Anonymous(ip, requestID string) Principal {
	return Principal{Kind: KindAnonymous, IP: ip, RequestID: requestID}
}

// Authenticated reports whether the principal is not anonymous.
func (p Principal) Authenticated() bool { return p.Kind != KindAnonymous && p.ID != "" }

// UserID returns the human user behind the principal (the owner for user API keys). Use it to
// attribute an action or to forbid one (self-approval), never to grant access: see SessionUserID.
func (p Principal) UserID() string {
	switch {
	case p.Kind == KindUser:
		return p.ID
	case p.Kind == KindAPIKey && p.OwnerKind == OwnerUser:
		return p.OwnerID
	}
	return ""
}

// SessionUserID returns the signed-in user, "" for any other principal. Rights a user holds without a
// permission (own profile, own documents) are granted on it: an API key is limited to its scopes.
func (p Principal) SessionUserID() string {
	if p.Kind == KindUser {
		return p.ID
	}
	return ""
}

// SteppedUp reports whether the session was validated with the given ACR within maxAge.
func (p Principal) SteppedUp(acr string, maxAge time.Duration, now time.Time) bool {
	return p.Kind == KindUser && p.ACR == acr && !p.AuthTime.IsZero() && now.Sub(p.AuthTime) <= maxAge
}

type ctxKey struct{}

type tokenKey struct{}

// WithToken stores the raw signed token in ctx, to forward it to internal services.
func WithToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, tokenKey{}, token)
}

// TokenFromContext returns the raw signed token stored in ctx.
func TokenFromContext(ctx context.Context) string {
	t, _ := ctx.Value(tokenKey{}).(string)
	return t
}

// WithContext stores p in ctx.
func WithContext(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}

// FromContext returns the principal stored in ctx, or an anonymous one.
func FromContext(ctx context.Context) Principal {
	if p, ok := ctx.Value(ctxKey{}).(Principal); ok {
		return p
	}
	return Principal{Kind: KindAnonymous}
}

// ServiceContext returns ctx acting as the given service, keeping the request ID.
func ServiceContext(ctx context.Context, service string) context.Context {
	return WithContext(ctx, Principal{ID: service, Kind: KindService, RequestID: FromContext(ctx).RequestID})
}
