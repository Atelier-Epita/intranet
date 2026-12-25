package keycloak

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
)

// Sync reconciles Keycloak-sourced assignments and imports login events.
type Sync struct {
	Source *Client
	Store  *store.Store
	Roles  *roles.Service
	Log    *slog.Logger
	// Logins enables the login events import.
	Logins bool
}

const watermark = "keycloak_events"

// SyncRoles makes the Keycloak-sourced assignments of every mapped role match Keycloak. A role that cannot be
// read, such as one missing from the realm, keeps its assignments and does not stop the others.
func (s *Sync) SyncRoles(ctx context.Context) error {
	rs, err := s.Store.MappedRoles(ctx)
	if err != nil {
		return err
	}
	var errs []error
	for _, r := range rs {
		if err := s.syncRole(ctx, r); err != nil {
			errs = append(errs, fmt.Errorf("role %s: %w", r.KeycloakRole, err))
		}
	}
	return errors.Join(errs...)
}

func (s *Sync) syncRole(ctx context.Context, r model.Role) error {
	members, err := s.Source.RoleMembers(ctx, r.KeycloakRole)
	if err != nil {
		return err
	}
	current, err := s.Store.FindAssignments(ctx, store.AssignmentFilter{RoleID: r.ID, SubjectKind: model.SubjectUser})
	if err != nil {
		return err
	}
	have := map[string]bool{}
	var stale []roles.Subject
	for _, a := range current {
		have[a.SubjectID] = true
		if a.Source == model.SourceKeycloak && !slices.Contains(members, a.SubjectID) {
			stale = append(stale, roles.Subject{Kind: model.SubjectUser, ID: a.SubjectID})
		}
	}
	var missing []roles.Subject
	for _, id := range members {
		if !have[id] && roles.ValidID(id) {
			missing = append(missing, roles.Subject{Kind: model.SubjectUser, ID: id})
		}
	}
	for batch := range slices.Chunk(missing, roles.MaxBulk) {
		if _, err := s.Roles.Assign(ctx, r.ID, batch, model.SourceKeycloak); err != nil {
			return err
		}
	}
	for batch := range slices.Chunk(stale, roles.MaxBulk) {
		if _, err := s.Roles.Unassign(ctx, r.ID, batch, model.SourceKeycloak); err != nil {
			return err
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
			UserAgent: model.ShortUA(e.Details.UserAgent), Outcome: model.LoginSuccess, Source: "keycloak",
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
	ctx = principal.ServiceContext(ctx, model.Service)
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
