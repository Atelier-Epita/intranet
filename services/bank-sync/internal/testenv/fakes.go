package testenv

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
)

// FakeName is the name of the scriptable provider.
const FakeName = "fake"

// Fake is a scriptable redirect-flow provider: codes "ok" succeed, the rest fail.
type Fake struct {
	mu sync.Mutex
	// Accs and Txs (per account ref) are returned by Accounts and Transactions.
	Accs []provider.Account
	Txs  map[string][]provider.Transaction
	// Err fails every data call; TxErr fails Transactions only; StartErr fails Start; RevokeErr fails Revoke.
	Err, TxErr, StartErr, RevokeErr error
	// Expires is the consent end of completed sessions and SessionSecret their credential.
	Expires       *time.Time
	SessionSecret string
	// LastStart is the last Start input; Windows records the requested date ranges.
	LastStart provider.Start
	Windows   [][2]time.Time
	Revoked   []string
}

// NewFake returns a fake provider with no data.
func NewFake() *Fake {
	return &Fake{Txs: map[string][]provider.Transaction{}, SessionSecret: "session-secret"}
}

// Name implements provider.Provider.
func (f *Fake) Name() string { return FakeName }

// Start implements provider.Provider.
func (f *Fake) Start(_ context.Context, in provider.Start) (provider.Started, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.LastStart = in
	return provider.Started{AuthURL: "https://bank.example/auth?state=" + in.State}, f.StartErr
}

// Complete implements provider.Provider.
func (f *Fake) Complete(_ context.Context, code string) (provider.Session, error) {
	if code != "ok" {
		return provider.Session{}, provider.ErrConsent
	}
	return provider.Session{Secret: f.SessionSecret, ExpiresAt: f.Expires}, nil
}

// Accounts implements provider.Provider.
func (f *Fake) Accounts(context.Context, provider.Session) ([]provider.Account, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Accs, f.Err
}

// Transactions implements provider.Provider.
func (f *Fake) Transactions(_ context.Context, _ provider.Session, ref string, from, to time.Time) ([]provider.Transaction, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Windows = append(f.Windows, [2]time.Time{from, to})
	if f.TxErr != nil {
		return nil, f.TxErr
	}
	return f.Txs[ref], f.Err
}

// Revoke implements provider.Provider.
func (f *Fake) Revoke(_ context.Context, s provider.Session) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Revoked = append(f.Revoked, s.Secret)
	return f.RevokeErr
}

// Authz is a fake authorizer granting scopes per user and permission.
type Authz struct {
	mu     sync.Mutex
	grants map[string]map[string]authzclient.Scope
	// Fail makes every call fail with a dependency error.
	Fail bool
	// Err, when set, is returned by every Check (e.g. a step-up requirement).
	Err error
	// Targets records the checked targets.
	Targets []string
}

// NewAuthz returns a fake with no grants.
func NewAuthz() *Authz { return &Authz{grants: map[string]map[string]authzclient.Scope{}} }

// Grant gives perm on scope to user ("*" for everyone).
func (a *Authz) Grant(user, perm string, scope authzclient.Scope) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.grants[user] == nil {
		a.grants[user] = map[string]authzclient.Scope{}
	}
	a.grants[user][perm] = scope
}

func (a *Authz) scope(ctx context.Context, perm string) (authzclient.Scope, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	id := principal.FromContext(ctx).ID
	if s, ok := a.grants[id][perm]; ok {
		return s, true
	}
	s, ok := a.grants["*"][perm]
	return s, ok
}

// Check implements api.Authorizer.
func (a *Authz) Check(ctx context.Context, perm string, target arn.ARN, _ ...arn.ARN) error {
	a.mu.Lock()
	a.Targets = append(a.Targets, target.String())
	a.mu.Unlock()
	switch {
	case a.Fail:
		return problem.Unavailable("authorization service unavailable")
	case a.Err != nil:
		return a.Err
	case !principal.FromContext(ctx).Authenticated():
		return problem.Unauthorized("authentication required")
	}
	s, ok := a.scope(ctx, perm)
	if !ok || !s.All && !slices.Contains(s.Sites, target.Site) && !slices.Contains(s.IDs, target.Leaf().ID) {
		return problem.Forbidden("permission denied")
	}
	return nil
}

// Lookup implements api.Authorizer.
func (a *Authz) Lookup(ctx context.Context, perm string) (authzclient.Scope, error) {
	if a.Fail {
		return authzclient.Scope{}, problem.Unavailable("authorization service unavailable")
	}
	s, _ := a.scope(ctx, perm)
	return s, nil
}
