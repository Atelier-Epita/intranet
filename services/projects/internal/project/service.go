package project

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/clients"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

// RoleAdmin manages project roles in authz with the service identity.
type RoleAdmin interface {
	ProjectRoles(ctx context.Context, site, projectID string) ([]clients.Role, error)
	CreateProjectRole(ctx context.Context, site, projectID string, in clients.RoleInput) (clients.Role, error)
	AssignProjectRole(ctx context.Context, site, projectID, roleID string, userIDs []string) error
	DeleteProjectRole(ctx context.Context, site, projectID, roleID string) error
	Role(ctx context.Context, roleID string) (clients.Role, error)
	RevokeProjectKeys(ctx context.Context, site, projectID string) error
}

// Service handles project commands, queries and synchronisation.
type Service struct {
	Store      *store.Store
	Roles      RoleAdmin
	PurgeDelay time.Duration
	Log        *slog.Logger
	Clock      clock.Func
}

var errNotFound = problem.NotFound("project_not_found", "project not found")

func unavailable(err error) error { return problem.Unavailable("project store unavailable").Wrap(err) }

// load returns the project state, deleted or not.
func (s *Service) load(ctx context.Context, id string) (Project, bool, error) {
	if !ids.Valid(id) {
		return Project{}, false, nil
	}
	p, found, err := mongox.Get[Project](ctx, s.Store.Projects, mongox.ByID(id))
	if err != nil {
		return p, false, unavailable(err)
	}
	return withModules(p), found, nil
}

// Load returns a live project or a not found problem.
func (s *Service) Load(ctx context.Context, id string) (Project, error) {
	p, found, err := s.load(ctx, id)
	switch {
	case err != nil:
		return p, err
	case !found || p.DeletedAt != nil:
		return p, errNotFound
	}
	return p, nil
}

// Prepare validates in and returns a new, unsaved project owned by the user in ctx.
func (s *Service) Prepare(ctx context.Context, in Input) (Project, error) {
	uid := principal.FromContext(ctx).UserID() //nolint:forbidigo // attribution
	if uid == "" {
		return Project{}, problem.Forbidden("a user account is required")
	}
	now := s.Clock.Now()
	p := Project{
		ID: eventstore.NewID(), SiteID: in.SiteID, Name: in.Name, Description: in.Description, OwnerID: uid,
		Status: StatusDraft, CustomerID: in.CustomerID, OrderID: in.OrderID, Tags: in.Tags, Modules: in.Modules,
		DefaultModule: in.DefaultModule, PresetID: in.PresetID, MemberIDs: []string{uid},
		Roles: Roles{State: RolesPending, NextAttemptAt: &now}, CreatedAt: now,
	}
	if in.OrderID != "" { // sold work starts at once
		p.Status = StatusOngoing
	}
	p = withModules(p)
	return p, validate(&p)
}

// Create saves a prepared project, then provisions its roles (left pending when authz is down).
func (s *Service) Create(ctx context.Context, p Project) (Project, error) {
	err := s.save(ctx, &p, 0, "create", eventstore.Change{Type: EventCreated, Data: CreatedData{
		ProjectID: p.ID, SiteID: p.SiteID, Name: p.Name, OwnerID: p.OwnerID, Status: p.Status,
		CustomerID: p.CustomerID, OrderID: p.OrderID, Tags: p.Tags,
	}})
	if err != nil {
		return p, err
	}
	if out, _ := s.Provision(ctx, p.ID); out.ID == p.ID {
		p = out
	}
	return p, nil
}

// Update applies patch to p.
func (s *Service) Update(ctx context.Context, p Project, patch Patch) (Project, error) {
	next := p
	var fields []string
	set := func(field string, changed bool) {
		if changed {
			fields = append(fields, field)
		}
	}
	if patch.Name != nil {
		next.Name = *patch.Name
	}
	if patch.Description != nil {
		next.Description = *patch.Description
	}
	if patch.CustomerID != nil {
		next.CustomerID = *patch.CustomerID
	}
	if patch.Tags != nil {
		next.Tags = *patch.Tags
	}
	if patch.Modules != nil {
		next.Modules = append([]string{}, *patch.Modules...)
	}
	if err := validate(&next); err != nil {
		return p, err
	}
	set("name", next.Name != p.Name)
	set("description", next.Description != p.Description)
	set("customer_id", next.CustomerID != p.CustomerID)
	set("tags", !slices.Equal(next.Tags, p.Tags))
	set("modules", !slices.Equal(next.Modules, p.Modules))
	if len(fields) == 0 {
		return p, nil
	}
	err := s.save(ctx, &next, p.Version, "update", eventstore.Change{Type: EventUpdated, Data: UpdatedData{
		ProjectID: p.ID, Fields: fields, Name: next.Name, CustomerID: next.CustomerID, Tags: next.Tags,
	}})
	return next, err
}

// ChangeStatus moves p to status to.
func (s *Service) ChangeStatus(ctx context.Context, p Project, to string) (Project, error) {
	if !ValidStatus(to) {
		return p, problem.Validation(map[string]string{"status": "invalid"})
	}
	if !CanTransition(p.Status, to) {
		return p, problem.Conflict("invalid_transition", "the project cannot move from "+p.Status+" to "+to)
	}
	next := p
	now := s.Clock.Now()
	next.Status, next.StatusChangedAt = to, &now
	err := s.save(ctx, &next, p.Version, "status", eventstore.Change{Type: EventStatusChanged,
		Data: StatusChangedData{ProjectID: p.ID, From: p.Status, To: to}})
	return next, err
}

// Delete soft-deletes p and revokes its API keys; it is purged after the purge delay.
func (s *Service) Delete(ctx context.Context, p Project) error {
	now := s.Clock.Now()
	purge := now.Add(s.PurgeDelay)
	p.DeletedAt, p.PurgeAt = &now, &purge
	err := s.save(ctx, &p, p.Version, "delete", eventstore.Change{Type: EventDeleted,
		Data: DeletedData{ProjectID: p.ID, SiteID: p.SiteID, PurgeAt: purge}})
	if err != nil {
		return err
	}
	if err := s.revokeKeys(ctx, p); err != nil { // left to RevokeKeysDue
		s.Log.WarnContext(ctx, "project keys not revoked, retrying later", "project", p.ID, "err", err)
	}
	return nil
}

// save commits changes and the new state of p with an audit record; p.Version is updated.
func (s *Service) save(ctx context.Context, p *Project, expected int64, action string, changes ...eventstore.Change) error {
	return s.saveOutcome(ctx, p, expected, action, audit.Success, changes...)
}

func (s *Service) saveOutcome(ctx context.Context, p *Project, expected int64, action string, outcome audit.Outcome, changes ...eventstore.Change) error {
	p.UpdatedAt = s.Clock.Now()
	if p.Tags == nil {
		p.Tags = []string{}
	}
	if p.MemberIDs == nil {
		p.MemberIDs = []string{}
	}
	if p.SearchTerms == nil {
		p.SearchTerms = []string{}
	}
	rec := audit.New(ctx, store.Service, "projects.project."+action, p.ARN().String(), outcome)
	v, err := s.Store.Events.Save(ctx, eventstore.Commit{
		AggregateType: "project", AggregateID: p.ID, Site: p.SiteID, ExpectedVersion: expected,
		Changes: changes, State: p, StateColl: s.Store.Projects, Audit: []audit.Record{rec},
	})
	if errors.Is(err, eventstore.ErrConcurrency) {
		return errConcurrent
	}
	if err != nil {
		return unavailable(err)
	}
	p.Version = v
	return nil
}

var errConcurrent = problem.Conflict("concurrent_modification", "project was modified concurrently, retry")

// mutate reloads a live project and saves what fn changes, retrying on concurrent modifications
// (background flows). A successful action without changes is not saved.
func (s *Service) mutate(ctx context.Context, id, action string, outcome audit.Outcome, fn func(p *Project) []eventstore.Change) (Project, error) {
	for range 5 {
		p, err := s.Load(ctx, id)
		if err != nil {
			return p, err
		}
		expected := p.Version
		changes := fn(&p)
		if len(changes) == 0 && outcome == audit.Success {
			return p, nil
		}
		err = s.saveOutcome(ctx, &p, expected, action, outcome, changes...)
		if !errors.Is(err, errConcurrent) {
			return p, err
		}
	}
	return Project{}, errConcurrent
}
