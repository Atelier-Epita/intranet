package store

import (
	"context"
	"fmt"
	"strings"

	immu "github.com/codenotary/immudb/pkg/client"
)

// call runs fn with the client and, if immudb has dropped the session (server restart, or
// no heartbeat for longer than its inactivity timeout, e.g. after a host suspend), reopens
// it and runs fn once more.
func (s *Store) call(ctx context.Context, fn func(immu.ImmuClient) error) error {
	id, err := s.run(fn)
	if !sessionLost(s.c, err) {
		return err
	}
	if rerr := s.reopen(ctx, id); rerr != nil {
		return fmt.Errorf("%w (reopen: %w)", err, rerr)
	}
	_, err = s.run(fn)
	return err
}

// run calls fn while no reopen is in progress and returns the session it used.
func (s *Store) run(fn func(immu.ImmuClient) error) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.c.GetSessionID(), fn(s.c)
}

// reopen replaces the session lost is part of; it is a no-op if another caller already did.
func (s *Store) reopen(ctx context.Context, lost string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.c.IsConnected() && s.c.GetSessionID() != lost {
		return nil
	}
	if s.c.IsConnected() {
		_ = s.c.CloseSession(ctx) // fails server-side, but resets the client
	}
	if err := s.c.OpenSession(ctx, []byte(s.o.User), []byte(s.o.Password), s.o.Database); err != nil {
		return fmt.Errorf("store: reopen session: %w", err)
	}
	s.o.Logger.Info("immudb session reopened")
	return nil
}

// sessionLost reports whether err means the session is gone and must be reopened.
func sessionLost(c immu.ImmuClient, err error) bool {
	if err == nil {
		return false
	}
	if !c.IsConnected() { // a previous reopen failed
		return true
	}
	msg := err.Error()
	return strings.Contains(msg, "no session found") || strings.Contains(msg, "session not found")
}
