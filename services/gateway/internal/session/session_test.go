package session_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/gateway/internal/kv"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/session"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/testutil"
)

func newStore(t *testing.T) (*session.Store, *time.Time) {
	c, _ := testutil.Valkey(t)
	st := session.NewStore(c, time.Hour, 3*time.Hour)
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	st.Now = func() time.Time { return now }
	return st, &now
}

func TestLifecycle(t *testing.T) {
	ctx := context.Background()
	st, now := newStore(t)
	s := &session.Session{UserID: "u1", Method: session.MethodDev, Email: "a@b.c"}
	if err := st.Create(ctx, s); err != nil || len(s.ID) != 43 {
		t.Fatalf("create: %v %q", err, s.ID)
	}
	got, err := st.Get(ctx, s.ID)
	if err != nil || got.UserID != "u1" || got.Email != "a@b.c" {
		t.Fatalf("get: %v %+v", err, got)
	}
	// Activity within the idle timeout keeps the session alive.
	for range 3 {
		*now = now.Add(50 * time.Minute)
		if _, err := st.Get(ctx, s.ID); err != nil {
			t.Fatalf("touch: %v", err)
		}
	}
	// Absolute lifetime (3h) is exceeded after 3h20.
	*now = now.Add(50 * time.Minute)
	if _, err := st.Get(ctx, s.ID); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("absolute: %v", err)
	}
	if err := st.Update(ctx, s); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("save expired: %v", err)
	}
}

func TestIdleAndRotate(t *testing.T) {
	ctx := context.Background()
	st, now := newStore(t)
	s := &session.Session{UserID: "u1", Method: session.MethodOIDC}
	_ = st.Create(ctx, s)
	old := s.ID
	if err := st.Rotate(ctx, s); err != nil || s.ID == old {
		t.Fatalf("rotate: %v", err)
	}
	if _, err := st.Get(ctx, old); !errors.Is(err, session.ErrNotFound) {
		t.Fatal("old id still valid")
	}
	*now = now.Add(61 * time.Minute)
	if _, err := st.Get(ctx, s.ID); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("idle: %v", err)
	}
	if _, err := st.Get(ctx, ""); !errors.Is(err, session.ErrNotFound) {
		t.Fatal("empty id")
	}
	if err := st.Delete(ctx, ""); err != nil {
		t.Fatal(err)
	}
}

// TestConcurrentLogout: a request that loaded a session before its logout never brings it back.
func TestConcurrentLogout(t *testing.T) {
	ctx := context.Background()
	for name, use := range map[string]func(*session.Store, *session.Session) error{
		"update": func(st *session.Store, s *session.Session) error { return st.Update(ctx, s) },
		"rotate": func(st *session.Store, s *session.Session) error { return st.Rotate(ctx, s) },
	} {
		c, m := testutil.Valkey(t)
		st := session.NewStore(c, time.Hour, time.Hour)
		s := &session.Session{UserID: "u1"}
		_ = st.Create(ctx, s)
		_ = st.Delete(ctx, s.ID)
		if err := use(st, s); !errors.Is(err, session.ErrNotFound) || len(m.Keys()) != 0 {
			t.Errorf("%s: %v, keys %v", name, err, m.Keys())
		}
	}

	// Get reads the clock between loading the session and writing its last activity.
	st, now := newStore(t)
	s := &session.Session{UserID: "u1"}
	_ = st.Create(ctx, s)
	*now = now.Add(5 * time.Minute)
	st.Now = func() time.Time {
		_ = st.Delete(ctx, s.ID)
		return *now
	}
	for range 2 {
		if _, err := st.Get(ctx, s.ID); !errors.Is(err, session.ErrNotFound) {
			t.Fatalf("touch: %v", err)
		}
	}
}

func TestFlowsAndLocks(t *testing.T) {
	ctx := context.Background()
	st, _ := newStore(t)
	f := session.Flow{Verifier: "v", Nonce: "n", Redirect: "/app"}
	if err := st.SaveFlow(ctx, "state", f, time.Minute); err != nil {
		t.Fatal(err)
	}
	got, err := st.TakeFlow(ctx, "state")
	if err != nil || got != f {
		t.Fatalf("take: %v %+v", err, got)
	}
	if _, err := st.TakeFlow(ctx, "state"); !errors.Is(err, session.ErrNotFound) {
		t.Fatal("flow reused")
	}
	if _, err := st.TakeFlow(ctx, ""); !errors.Is(err, session.ErrNotFound) {
		t.Fatal("empty state")
	}
	if !st.TryLock(ctx, "refresh", "id", time.Second) || st.TryLock(ctx, "refresh", "id", time.Second) {
		t.Fatal("lock")
	}
}

func TestUnavailable(t *testing.T) {
	ctx := context.Background()
	st := session.NewStore(&kv.Client{}, time.Hour, time.Hour)
	s := &session.Session{UserID: "u"}
	if err := st.Create(ctx, s); !errors.Is(err, kv.ErrUnavailable) {
		t.Fatal(err)
	}
	if _, err := st.Get(ctx, "x"); !errors.Is(err, kv.ErrUnavailable) {
		t.Fatal(err)
	}
	if err := st.Delete(ctx, "x"); !errors.Is(err, kv.ErrUnavailable) {
		t.Fatal(err)
	}
	if err := st.Rotate(ctx, s); !errors.Is(err, kv.ErrUnavailable) {
		t.Fatal(err)
	}
	if err := st.SaveFlow(ctx, "s", session.Flow{}, time.Minute); !errors.Is(err, kv.ErrUnavailable) {
		t.Fatal(err)
	}
	if _, err := st.TakeFlow(ctx, "s"); !errors.Is(err, kv.ErrUnavailable) {
		t.Fatal(err)
	}
	if st.TryLock(ctx, "a", "b", time.Second) {
		t.Fatal("lock without valkey")
	}
}

func TestCommandErrors(t *testing.T) {
	ctx := context.Background()
	c, m := testutil.Valkey(t)
	st := session.NewStore(c, time.Hour, time.Hour)
	m.SetError("boom")
	if err := st.Create(ctx, &session.Session{UserID: "u"}); err == nil || errors.Is(err, session.ErrNotFound) {
		t.Fatalf("save: %v", err)
	}
	if err := st.SaveFlow(ctx, "st", session.Flow{}, time.Minute); err == nil {
		t.Fatal("save flow")
	}
	if _, err := st.TakeFlow(ctx, "st"); err == nil || errors.Is(err, session.ErrNotFound) {
		t.Fatalf("take flow: %v", err)
	}
}

func TestCorrupt(t *testing.T) {
	ctx := context.Background()
	c, m := testutil.Valkey(t)
	st := session.NewStore(c, time.Hour, time.Hour)
	s := &session.Session{UserID: "u"}
	_ = st.Create(ctx, s)
	_ = st.SaveFlow(ctx, "st", session.Flow{}, time.Minute)
	for _, k := range m.Keys() {
		_ = m.Set(k, "{bad")
	}
	if _, err := st.Get(ctx, s.ID); err == nil {
		t.Fatal("corrupt session accepted")
	}
	if _, err := st.TakeFlow(ctx, "st"); err == nil {
		t.Fatal("corrupt flow accepted")
	}
	m.Close()
	if _, err := st.Get(ctx, s.ID); err == nil {
		t.Fatal("expected error with valkey down")
	}
}
