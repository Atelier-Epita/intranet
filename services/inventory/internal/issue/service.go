package issue

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
)

// Service handles issues.
type Service struct {
	Store *store.Store
	Items *item.Service
	Clock clock.Func
}

// Load returns an issue.
func (s *Service) Load(ctx context.Context, id string) (Issue, error) {
	return store.Load[Issue](ctx, s.Store.Issues, mongox.ByID(id), errNotFound, unavailable)
}

// save commits an event and the new state against the version of is, then updates that version.
func (s *Service) save(ctx context.Context, is *Issue, action, event string, data Data) error {
	rec := s.Store.Record(ctx, "inventory.issue."+action, is.ARN().String()).
		WithRef("item", item.ARN(is.SiteID, is.ItemID).String())
	v, err := s.Store.Events.Save(ctx, eventstore.Commit{
		AggregateType: "issue", AggregateID: is.ID, Site: is.SiteID, ExpectedVersion: is.Version,
		Changes: []eventstore.Change{{Type: event, Data: data}}, State: is, StateColl: s.Store.Issues, Audit: []audit.Record{rec},
	})
	if errors.Is(err, eventstore.ErrConcurrency) {
		return errConcurrent
	}
	if err != nil {
		return unavailable(err)
	}
	is.Version = v
	return nil
}

// Prepare validates an input and builds the issue (the caller checks the report permission on it).
func (s *Service) Prepare(ctx context.Context, in Input) (Issue, error) {
	if err := validate(in.Title, in.Description, in.Photos, ""); err != nil {
		return Issue{}, err
	}
	it, err := s.Items.Load(ctx, in.ItemID)
	if err != nil || it.DeletedAt != nil {
		if err == nil || problem.From(err).Status == http.StatusNotFound {
			err = problem.Validation(map[string]string{"item_id": "not_found"})
		}
		return Issue{}, err
	}
	now := s.Clock.Now()
	photos := in.Photos
	if photos == nil {
		photos = []string{}
	}
	return Issue{ID: eventstore.NewID(), ItemID: it.ID, SiteID: it.SiteID, ProjectID: it.ProjectID,
		Title: strings.TrimSpace(in.Title), Description: in.Description, Photos: photos, Status: StatusOpen,
		ReportedBy: principal.FromContext(ctx).ID, CreatedAt: now, UpdatedAt: now}, nil
}

// Report stores a prepared issue.
func (s *Service) Report(ctx context.Context, is Issue) (Issue, error) {
	err := s.save(ctx, &is, "report", EventReported, is.data())
	return is, err
}

// Update edits an issue.
func (s *Service) Update(ctx context.Context, id string, p Patch) (Issue, error) {
	is, err := s.Load(ctx, id)
	if err != nil {
		return is, err
	}
	if p.Title != nil {
		is.Title = strings.TrimSpace(*p.Title)
	}
	if p.Description != nil {
		is.Description = *p.Description
	}
	if p.Photos != nil {
		is.Photos = *p.Photos
	}
	if p.AssigneeID != nil {
		is.AssigneeID = *p.AssigneeID
	}
	if is.Photos == nil {
		is.Photos = []string{}
	}
	if err := validate(is.Title, is.Description, is.Photos, is.AssigneeID); err != nil {
		return is, err
	}
	is.UpdatedAt = s.Clock.Now()
	err = s.save(ctx, &is, "update", EventUpdated, is.data())
	return is, err
}

// SetStatus moves an issue through its lifecycle; resolving records the resolution.
func (s *Service) SetStatus(ctx context.Context, id, status, resolution string) (Issue, error) {
	is, err := s.Load(ctx, id)
	if err != nil || is.Status == status {
		return is, err
	}
	from := is.Status
	is.Status, is.UpdatedAt = status, s.Clock.Now()
	is.ResolvedAt = nil
	if status == StatusResolved {
		is.Resolution, is.ResolvedAt = resolution, &is.UpdatedAt
	}
	if status == StatusInProgress && is.AssigneeID == "" {
		is.AssigneeID = principal.FromContext(ctx).ID
	}
	d := is.data()
	d.From = from
	err = s.save(ctx, &is, "status_change", EventStatusChanged, d)
	return is, err
}

// Filter narrows an issue list.
type Filter struct {
	Site    string
	ItemID  string
	Status  string
	Project string
	Scope   authzclient.Scope
}

// List returns up to limit issues after the given ID.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Issue, error) {
	d := store.Where("site_id", f.Site, "item_id", f.ItemID, "status", f.Status, "project_id", f.Project)
	out, err := mongox.Page[Issue](ctx, s.Store.Issues, store.InScope(d, f.Scope, "site_id", "project_id", "item_id"), after, limit)
	return out, unavailable(err)
}
