package keycloak

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/authz/internal/consumer"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
)

// Source reads Keycloak.
type Source interface {
	RoleMembers(ctx context.Context, role string) ([]string, error)
	LoginEvents(ctx context.Context, since time.Time) ([]Event, error)
}

// Store reads mapped roles and assignments and stores logins.
type Store interface {
	MappedRoles(ctx context.Context) ([]model.Role, error)
	FindAssignments(ctx context.Context, f store.AssignmentFilter) ([]model.Assignment, error)
	AddLogin(ctx context.Context, l model.Login) error
	Watermark(ctx context.Context, name string) (time.Time, error)
	SetWatermark(ctx context.Context, name string, t time.Time) error
}

// Assigner changes assignments.
type Assigner interface {
	Assign(ctx context.Context, roleID string, subjects []roles.Subject, src model.Source) ([]model.Assignment, error)
	Unassign(ctx context.Context, roleID string, subjects []roles.Subject, src model.Source) (int, error)
}

// Sync reconciles Keycloak-sourced assignments and imports login events.
type Sync struct {
	Source   Source
	Store    Store
	Assigner Assigner
	Log      *slog.Logger
	// Logins enables the login events import.
	Logins bool
}

const watermark = "keycloak_events"

func chunks(subjects []roles.Subject) [][]roles.Subject {
	var out [][]roles.Subject
	for len(subjects) > 0 {
		n := min(len(subjects), roles.MaxBulk)
		out, subjects = append(out, subjects[:n]), subjects[n:]
	}
	return out
}

// SyncRoles makes the Keycloak-sourced assignments of every mapped role match Keycloak.
func (s *Sync) SyncRoles(ctx context.Context) error {
	rs, err := s.Store.MappedRoles(ctx)
	if err != nil {
		return err
	}
	for _, r := range rs {
		members, err := s.Source.RoleMembers(ctx, r.KeycloakRole)
		if err != nil {
			return fmt.Errorf("role %s: %w", r.KeycloakRole, err)
		}
		want := map[string]bool{}
		for _, id := range members {
			want[id] = true
		}
		current, err := s.Store.FindAssignments(ctx, store.AssignmentFilter{RoleID: r.ID, SubjectKind: model.SubjectUser})
		if err != nil {
			return err
		}
		have := map[string]bool{}
		var stale []roles.Subject
		for _, a := range current {
			have[a.SubjectID] = true
			if a.Source == model.SourceKeycloak && !want[a.SubjectID] {
				stale = append(stale, roles.Subject{Kind: model.SubjectUser, ID: a.SubjectID})
			}
		}
		var missing []roles.Subject
		for _, id := range members {
			if !have[id] && roles.ValidID(id) {
				missing = append(missing, roles.Subject{Kind: model.SubjectUser, ID: id})
			}
		}
		for _, batch := range chunks(missing) {
			if _, err := s.Assigner.Assign(ctx, r.ID, batch, model.SourceKeycloak); err != nil {
				return err
			}
		}
		for _, batch := range chunks(stale) {
			if _, err := s.Assigner.Unassign(ctx, r.ID, batch, model.SourceKeycloak); err != nil {
				return err
			}
		}
	}
	return nil
}

// SyncLogins imports the login events newer than the stored watermark.
func (s *Sync) SyncLogins(ctx context.Context) error {
	since, err := s.Store.Watermark(ctx, watermark)
	if err != nil {
		return err
	}
	if since.IsZero() {
		since = time.Now().Add(-24 * time.Hour)
	}
	evs, err := s.Source.LoginEvents(ctx, since)
	if err != nil {
		return err
	}
	latest := since
	for _, e := range evs {
		t := time.UnixMilli(e.Time).UTC()
		id := e.ID
		if id == "" {
			id = fmt.Sprintf("%d:%s:%s:%s", e.Time, e.Type, e.UserID, e.SessionID)
		}
		l := model.Login{
			ID: ids.NewAt(t), EventID: "keycloak:" + id, UserID: e.UserID, Time: t, IP: e.IPAddress,
			UserAgent: consumer.ShortUA(e.Details.UserAgent), Outcome: model.LoginSuccess, Source: "keycloak",
		}
		if e.Type == "LOGIN_ERROR" {
			l.Outcome, l.Reason = model.LoginFailure, e.Error
		}
		if err := s.Store.AddLogin(ctx, l); err != nil {
			return err
		}
		if t.After(latest) {
			latest = t
		}
	}
	return s.Store.SetWatermark(ctx, watermark, latest)
}

// Run syncs every interval until ctx ends.
func (s *Sync) Run(ctx context.Context, interval time.Duration) error {
	ctx = consumer.ServiceContext(ctx)
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		if err := s.SyncRoles(ctx); err != nil && ctx.Err() == nil {
			s.Log.WarnContext(ctx, "keycloak role sync failed", "err", err)
		}
		if s.Logins {
			if err := s.SyncLogins(ctx); err != nil && ctx.Err() == nil {
				s.Log.WarnContext(ctx, "keycloak login import failed", "err", err)
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}
