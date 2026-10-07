// Package tuples keeps Permify in sync with MongoDB, the source of truth.
package tuples

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
)

// Writer writes tuples to Permify.
type Writer interface {
	Apply(ctx context.Context, add, del []schema.Tuple) error
	Reconcile(ctx context.Context, want []schema.Tuple) (int, int, error)
}

// Source reads the desired state.
type Source interface {
	AllRoles(ctx context.Context) ([]model.Role, error)
	FindAssignments(ctx context.Context, f store.AssignmentFilter) ([]model.Assignment, error)
	FindKeys(ctx context.Context, f store.KeyFilter) ([]model.APIKey, error)
}

// Syncer applies incremental changes and periodically reconciles the full state.
// A mutex serialises both so that a reconciliation never undoes a concurrent change.
type Syncer struct {
	w    Writer
	src  Source
	log  *slog.Logger
	mu   sync.Mutex
	kick chan struct{}
}

// New returns a syncer.
func New(w Writer, src Source, log *slog.Logger) *Syncer {
	return &Syncer{w: w, src: src, log: log, kick: make(chan struct{}, 1)}
}

// Apply writes a change. Failures are logged and trigger a reconciliation, since MongoDB
// already holds the change.
func (s *Syncer) Apply(ctx context.Context, add, del []schema.Tuple) {
	if len(add) == 0 && len(del) == 0 {
		return
	}
	s.mu.Lock()
	err := s.w.Apply(ctx, add, del)
	s.mu.Unlock()
	if err != nil {
		s.log.ErrorContext(ctx, "permify sync failed, reconciliation scheduled", "err", err)
		s.Kick()
	}
}

// Kick schedules a reconciliation.
func (s *Syncer) Kick() {
	select {
	case s.kick <- struct{}{}:
	default:
	}
}

// Desired returns every tuple MongoDB implies.
func (s *Syncer) Desired(ctx context.Context) ([]schema.Tuple, error) {
	roles, err := s.src.AllRoles(ctx)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]model.Role, len(roles))
	var out []schema.Tuple
	for _, r := range roles {
		byID[r.ID] = r
		out = append(out, schema.RoleTuples(r)...)
	}
	as, err := s.src.FindAssignments(ctx, store.AssignmentFilter{})
	if err != nil {
		return nil, err
	}
	for _, a := range as {
		if r, ok := byID[a.RoleID]; ok {
			out = append(out, schema.MembershipTuple(r, a.SubjectKind, a.SubjectID))
		}
	}
	keys, err := s.src.FindKeys(ctx, store.KeyFilter{Active: true})
	if err != nil {
		return nil, err
	}
	for _, k := range keys {
		out = append(out, schema.KeyTuples(k)...)
	}
	return out, nil
}

// Reconcile rebuilds Permify tuples from MongoDB.
func (s *Syncer) Reconcile(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	want, err := s.Desired(ctx)
	if err != nil {
		return err
	}
	add, del, err := s.w.Reconcile(ctx, want)
	if err != nil {
		return err
	}
	if add > 0 || del > 0 {
		s.log.InfoContext(ctx, "permify reconciled", "added", add, "deleted", del)
	}
	return nil
}

// Run reconciles every interval and on kicks until ctx ends.
func (s *Syncer) Run(ctx context.Context, interval time.Duration) error {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		case <-s.kick:
		}
		if err := s.Reconcile(ctx); err != nil && ctx.Err() == nil {
			s.log.WarnContext(ctx, "permify reconciliation failed", "err", err)
		}
	}
}
