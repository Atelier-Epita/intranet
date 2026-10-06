// Package session stores browser sessions and login flows in Valkey.
//
// Session IDs are random 256-bit values; only their SHA-256 is used as key, so
// a Valkey dump does not leak usable session cookies. Tokens never leave the
// gateway.
package session

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/valkey-io/valkey-go"

	"github.com/Atelier-Epita/intranet/services/gateway/internal/kv"
)

// ErrNotFound is returned for unknown or expired sessions and flows.
var ErrNotFound = errors.New("session: not found")

// Method is how the session was authenticated.
type Method string

// Login methods.
const (
	MethodOIDC Method = "oidc"
	MethodDev  Method = "dev"
)

// Session is a browser session.
type Session struct {
	ID           string    `json:"-"`
	UserID       string    `json:"uid"`
	DisplayName  string    `json:"name,omitempty"`
	Email        string    `json:"email,omitempty"`
	AvatarURL    string    `json:"avatar,omitempty"`
	Locale       string    `json:"locale,omitempty"`
	Method       Method    `json:"method"`
	ACR          string    `json:"acr,omitempty"`
	AuthTime     time.Time `json:"auth_time,omitzero"`
	CreatedAt    time.Time `json:"created_at"`
	LastSeen     time.Time `json:"last_seen"`
	AccessToken  string    `json:"at,omitempty"`
	RefreshToken string    `json:"rt,omitempty"`
	IDToken      string    `json:"idt,omitempty"`
	TokenExpiry  time.Time `json:"exp,omitzero"`
}

// Store persists sessions.
type Store struct {
	kv       *kv.Client
	idle     time.Duration
	absolute time.Duration
	// Now returns the current time (tests).
	Now func() time.Time
}

// touchEvery bounds how often LastSeen is written back.
const touchEvery = time.Minute

// NewStore returns a store with the given idle timeout and absolute lifetime.
func NewStore(k *kv.Client, idle, absolute time.Duration) *Store {
	return &Store{kv: k, idle: idle, absolute: absolute, Now: time.Now}
}

// NewID returns a random URL-safe 256-bit identifier.
func NewID() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func hashKey(kind, id string) string {
	h := sha256.Sum256([]byte(id))
	return kv.Prefix + kind + ":" + hex.EncodeToString(h[:])
}

// Create assigns a new ID to s and saves it.
func (st *Store) Create(ctx context.Context, s *Session) error {
	now := st.Now()
	s.ID, s.CreatedAt, s.LastSeen = NewID(), now, now
	return st.Save(ctx, s)
}

// Rotate moves s to a new ID, keeping its creation time.
func (st *Store) Rotate(ctx context.Context, s *Session) error {
	if err := st.Delete(ctx, s.ID); err != nil {
		return err
	}
	s.ID, s.LastSeen = NewID(), st.Now()
	return st.Save(ctx, s)
}

// Save writes s with a TTL bounded by the idle timeout and the absolute lifetime.
func (st *Store) Save(ctx context.Context, s *Session) error {
	ttl := min(st.idle, s.CreatedAt.Add(st.absolute).Sub(st.Now()))
	if ttl <= 0 {
		return ErrNotFound
	}
	b, err := json.Marshal(s) //nolint:gosec // tokens are stored server-side in Valkey on purpose (BFF)
	if err != nil {
		return fmt.Errorf("session: marshal: %w", err)
	}
	c, err := st.kv.Get()
	if err != nil {
		return err
	}
	cmd := c.B().Set().Key(hashKey("sess", s.ID)).Value(string(b)).Px(ttl).Build()
	if err := c.Do(ctx, cmd).Error(); err != nil {
		return fmt.Errorf("session: save: %w", err)
	}
	return nil
}

// Get loads a live session and refreshes its idle timer.
func (st *Store) Get(ctx context.Context, id string) (*Session, error) {
	if id == "" {
		return nil, ErrNotFound
	}
	c, err := st.kv.Get()
	if err != nil {
		return nil, err
	}
	raw, err := c.Do(ctx, c.B().Get().Key(hashKey("sess", id)).Build()).ToString()
	if valkey.IsValkeyNil(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("session: get: %w", err)
	}
	var s Session
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return nil, fmt.Errorf("session: decode: %w", err)
	}
	s.ID = id
	now := st.Now()
	if now.Sub(s.LastSeen) > st.idle || now.Sub(s.CreatedAt) > st.absolute {
		_ = st.Delete(ctx, id)
		return nil, ErrNotFound
	}
	if now.Sub(s.LastSeen) > touchEvery {
		s.LastSeen = now
		if err := st.Save(ctx, &s); err != nil {
			return nil, err
		}
	}
	return &s, nil
}

// Delete removes a session; unknown IDs are ignored.
func (st *Store) Delete(ctx context.Context, id string) error {
	if id == "" {
		return nil
	}
	c, err := st.kv.Get()
	if err != nil {
		return err
	}
	return c.Do(ctx, c.B().Del().Key(hashKey("sess", id)).Build()).Error()
}

// TryLock acquires a short exclusive lock named name for the session (e.g. token refresh).
func (st *Store) TryLock(ctx context.Context, name, id string, ttl time.Duration) bool {
	c, err := st.kv.Get()
	if err != nil {
		return false
	}
	cmd := c.B().Set().Key(hashKey("lock:"+name, id)).Value("1").Nx().Px(ttl).Build()
	return c.Do(ctx, cmd).Error() == nil
}
