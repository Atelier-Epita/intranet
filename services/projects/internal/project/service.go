package project

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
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
}

// Service handles project commands, queries and synchronisation.
type Service struct {
	Store      *store.Store
	Roles      RoleAdmin
	PurgeDelay time.Duration
	Log        *slog.Logger
	Now        func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

var errNotFound = problem.NotFound("project_not_found", "project not found")

func unavailable(err error) error { return problem.Unavailable("project store unavailable").Wrap(err) }

// load returns the project state, deleted or not.
func (s *Service) load(ctx context.Context, id string) (Project, bool, error) {
	if !ids.Valid(id) {
		return Project{}, false, nil
	}
	p, found, err := store.Get[Project](ctx, s.Store.Projects, store.ByID(id))
	if err != nil {
		return p, false, unavailable(err)
	}
	return p, found, nil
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
	now := s.now()
	p := Project{
		ID: eventstore.NewID(), SiteID: in.SiteID, Name: in.Name, Description: in.Description, OwnerID: uid,
		Status: StatusDraft, CustomerID: in.CustomerID, OrderID: in.OrderID, Tags: in.Tags, MemberIDs: []string{uid},
		Roles: Roles{State: RolesPending, NextAttemptAt: &now}, CreatedAt: now,
	}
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
	if err := validate(&next); err != nil {
		return p, err
	}
	set("name", next.Name != p.Name)
	set("description", next.Description != p.Description)
	set("customer_id", next.CustomerID != p.CustomerID)
	set("tags", !slices.Equal(next.Tags, p.Tags))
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
	now := s.now()
	next.Status, next.StatusChangedAt = to, &now
	err := s.save(ctx, &next, p.Version, "status", eventstore.Change{Type: EventStatusChanged,
		Data: StatusChangedData{ProjectID: p.ID, From: p.Status, To: to}})
	return next, err
}

// Delete soft-deletes p; it is purged after the purge delay.
func (s *Service) Delete(ctx context.Context, p Project) error {
	now := s.now()
	purge := now.Add(s.PurgeDelay)
	p.DeletedAt, p.PurgeAt = &now, &purge
	return s.save(ctx, &p, p.Version, "delete", eventstore.Change{Type: EventDeleted,
		Data: DeletedData{ProjectID: p.ID, SiteID: p.SiteID, PurgeAt: purge}})
}

// save commits changes and the new state of p with an audit record; p.Version is updated.
func (s *Service) save(ctx context.Context, p *Project, expected int64, action string, changes ...eventstore.Change) error {
	return s.saveOutcome(ctx, p, expected, action, audit.Success, changes...)
}

func (s *Service) saveOutcome(ctx context.Context, p *Project, expected int64, action string, outcome audit.Outcome, changes ...eventstore.Change) error {
	p.UpdatedAt = s.now()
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

// mutate reloads a live project and applies fn, retrying on concurrent modifications (background
// flows). fn returns the action to audit ("" to skip saving) and the changes.
func (s *Service) mutate(ctx context.Context, id string, fn func(p *Project) (string, []eventstore.Change, error)) (Project, error) {
	for range 5 {
		p, err := s.Load(ctx, id)
		if err != nil {
			return p, err
		}
		expected := p.Version
		action, changes, err := fn(&p)
		if err != nil || action == "" {
			return p, err
		}
		err = s.save(ctx, &p, expected, action, changes...)
		if !errors.Is(err, errConcurrent) {
			return p, err
		}
	}
	return Project{}, errConcurrent
}
