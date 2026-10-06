// Package apikey authenticates API keys through authz, with a short Valkey cache.
//
// Cache entries are keyed by the SHA-256 of the raw key and invalidated by the
// authz.apikey.v1 events (revoked, rotated, deleted).
package apikey

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/netip"
	"regexp"
	"time"

	"connectrpc.com/connect"
	"github.com/valkey-io/valkey-go"

	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/gen/authz/v1/authzv1connect"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/kv"
)

// Errors returned by Authenticate.
var (
	ErrInvalid      = errors.New("apikey: invalid key")
	ErrExpired      = errors.New("apikey: key expired")
	ErrIPNotAllowed = errors.New("apikey: source address not allowed")
	ErrUnavailable  = errors.New("apikey: authz unavailable")
)

var format = regexp.MustCompile(`^atl_[A-Za-z0-9]{2,32}_[A-Za-z0-9_-]{8,256}$`)

// LooksLike reports whether token has the API key format atl_<prefix>_<secret>.
func LooksLike(token string) bool { return format.MatchString(token) }

// Key is the validated key metadata (cached).
type Key struct {
	ID        string   `json:"id"`
	OwnerKind string   `json:"owk"`
	OwnerID   string   `json:"owid"`
	CIDRs     []string `json:"cidrs,omitempty"`
	ExpiresAt int64    `json:"exp,omitempty"`
}

// Authenticator validates API keys.
type Authenticator struct {
	rpc authzv1connect.AuthzServiceClient
	kv  *kv.Client
	ttl time.Duration
	log *slog.Logger
	// Now returns the current time (tests).
	Now func() time.Time
}

// New returns an authenticator caching results for ttl.
func New(rpc authzv1connect.AuthzServiceClient, k *kv.Client, ttl time.Duration, log *slog.Logger) *Authenticator {
	return &Authenticator{rpc: rpc, kv: k, ttl: ttl, log: log, Now: time.Now}
}

func hash(raw string) string {
	h := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(h[:])
}

func cacheKey(h string) string  { return kv.Prefix + "ak:" + h }
func indexKey(id string) string { return kv.Prefix + "akid:" + id }

// Authenticate validates raw for a request coming from ip and returns the key principal.
func (a *Authenticator) Authenticate(ctx context.Context, raw, ip string) (principal.Principal, Key, error) {
	if !LooksLike(raw) {
		return principal.Principal{}, Key{}, ErrInvalid
	}
	h := hash(raw)
	k, ok := a.cached(ctx, h)
	if !ok {
		res, err := a.rpc.AuthenticateAPIKey(ctx, connect.NewRequest(&authzv1.AuthenticateAPIKeyRequest{Key: raw}))
		if err != nil {
			switch connect.CodeOf(err) {
			case connect.CodeUnauthenticated, connect.CodeNotFound, connect.CodePermissionDenied,
				connect.CodeInvalidArgument:
				return principal.Principal{}, Key{}, ErrInvalid
			}
			return principal.Principal{}, Key{}, errors.Join(ErrUnavailable, err)
		}
		m := res.Msg
		k = Key{ID: m.GetKeyId(), OwnerKind: m.GetOwnerKind(), OwnerID: m.GetOwnerId(),
			CIDRs: m.GetAllowedCidrs(), ExpiresAt: m.GetExpiresAt()}
		if k.ID == "" {
			return principal.Principal{}, Key{}, ErrInvalid
		}
		a.store(ctx, h, k)
	}
	if k.ExpiresAt > 0 && !a.Now().Before(time.Unix(k.ExpiresAt, 0)) {
		return principal.Principal{}, k, ErrExpired
	}
	if !allowed(k.CIDRs, ip) {
		return principal.Principal{}, k, ErrIPNotAllowed
	}
	return principal.Principal{
		ID: k.ID, Kind: principal.KindAPIKey, OwnerKind: principal.OwnerKind(k.OwnerKind), OwnerID: k.OwnerID,
	}, k, nil
}

func allowed(cidrs []string, ip string) bool {
	if len(cidrs) == 0 {
		return true
	}
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	addr = addr.Unmap()
	for _, c := range cidrs {
		if p, err := netip.ParsePrefix(c); err == nil && p.Contains(addr) {
			return true
		}
		if a, err := netip.ParseAddr(c); err == nil && a.Unmap() == addr {
			return true
		}
	}
	return false
}

func (a *Authenticator) cached(ctx context.Context, h string) (Key, bool) {
	c, err := a.kv.Get()
	if err != nil {
		return Key{}, false
	}
	raw, err := c.Do(ctx, c.B().Get().Key(cacheKey(h)).Build()).ToString()
	if err != nil {
		if !valkey.IsValkeyNil(err) {
			a.log.WarnContext(ctx, "api key cache read failed", "err", err)
		}
		return Key{}, false
	}
	var k Key
	if json.Unmarshal([]byte(raw), &k) != nil {
		return Key{}, false
	}
	return k, true
}

func (a *Authenticator) store(ctx context.Context, h string, k Key) {
	ttl := a.ttl
	if k.ExpiresAt > 0 {
		ttl = min(ttl, time.Unix(k.ExpiresAt, 0).Sub(a.Now()))
	}
	c, err := a.kv.Get()
	if err != nil || ttl <= 0 {
		return
	}
	b, _ := json.Marshal(k)
	cmds := valkey.Commands{
		c.B().Set().Key(cacheKey(h)).Value(string(b)).Px(ttl).Build(),
		c.B().Sadd().Key(indexKey(k.ID)).Member(h).Build(),
		c.B().Pexpire().Key(indexKey(k.ID)).Milliseconds(ttl.Milliseconds()).Build(),
	}
	for _, r := range c.DoMulti(ctx, cmds...) {
		if err := r.Error(); err != nil {
			a.log.WarnContext(ctx, "api key cache write failed", "err", err)
			return
		}
	}
}

// Invalidate drops every cached entry of a key.
func (a *Authenticator) Invalidate(ctx context.Context, keyID string) error {
	c, err := a.kv.Get()
	if err != nil {
		return err
	}
	hashes, err := c.Do(ctx, c.B().Smembers().Key(indexKey(keyID)).Build()).AsStrSlice()
	if err != nil {
		return err
	}
	cmds := valkey.Commands{c.B().Del().Key(indexKey(keyID)).Build()}
	for _, h := range hashes {
		cmds = append(cmds, c.B().Del().Key(cacheKey(h)).Build())
	}
	for _, r := range c.DoMulti(ctx, cmds...) {
		if err := r.Error(); err != nil {
			return err
		}
	}
	return nil
}
