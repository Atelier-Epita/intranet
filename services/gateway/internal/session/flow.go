package session

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/valkey-io/valkey-go"
)

// Flow is the state of a pending OIDC authorization request.
type Flow struct {
	Verifier string `json:"verifier"`
	Nonce    string `json:"nonce"`
	Redirect string `json:"redirect"`
	StepUp   bool   `json:"step_up,omitempty"`
}

// SaveFlow stores f under state for ttl.
func (st *Store) SaveFlow(ctx context.Context, state string, f Flow, ttl time.Duration) error {
	b, err := json.Marshal(f)
	if err != nil {
		return fmt.Errorf("session: marshal flow: %w", err)
	}
	c, err := st.kv.Get()
	if err != nil {
		return err
	}
	cmd := c.B().Set().Key(hashKey("flow", state)).Value(string(b)).Px(ttl).Build()
	if err := c.Do(ctx, cmd).Error(); err != nil {
		return fmt.Errorf("session: save flow: %w", err)
	}
	return nil
}

// TakeFlow returns and deletes the flow stored under state (single use).
func (st *Store) TakeFlow(ctx context.Context, state string) (Flow, error) {
	if state == "" {
		return Flow{}, ErrNotFound
	}
	c, err := st.kv.Get()
	if err != nil {
		return Flow{}, err
	}
	raw, err := c.Do(ctx, c.B().Getdel().Key(hashKey("flow", state)).Build()).ToString()
	if valkey.IsValkeyNil(err) {
		return Flow{}, ErrNotFound
	}
	if err != nil {
		return Flow{}, fmt.Errorf("session: take flow: %w", err)
	}
	var f Flow
	if err := json.Unmarshal([]byte(raw), &f); err != nil {
		return Flow{}, fmt.Errorf("session: decode flow: %w", err)
	}
	return f, nil
}
