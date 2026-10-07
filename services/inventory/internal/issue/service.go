package issue

import (
	"context"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
)

// Items loads items.
type Items interface {
	Load(ctx context.Context, id string) (item.Item, error)
}

// Service handles issues.
type Service struct {
	Store *store.Store
	Items Items
	Now   func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

// Load returns an issue.
func (s *Service) Load(ctx context.Context, id string) (Issue, error) {
	is, found, err := store.Get[Issue](ctx, s.Store.Issues, id)
	switch {
	case err != nil:
		return is, unavailable(err)
	case !found:
		return is, errNotFound
	}
	return is, nil
}

// Prepare validates an input and builds the issue (the caller checks the report permission on it).
func (s *Service) Prepare(ctx context.Context, in Input) (Issue, error) {
	if err := validate(in.Title, in.Description, in.Photos, ""); err != nil {
		return Issue{}, err
	}
	it, err := s.Items.Load(ctx, in.ItemID)
	if err != nil || it.DeletedAt != nil {
		if err == nil || problem.From(err).Status == 404 {
			err = problem.Validation(map[string]string{"item_id": "not_found"})
		}
		return Issue{}, err
	}
	now := s.now()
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
	err := save(ctx, s.Store, &is, 0, "report", eventstore.Change{Type: EventReported, Data: is.data()})
	return is, err
}

// Update edits an issue.
func (s *Service) Update(ctx context.Context, id string, p Patch) (Issue, error) {
	is, err := s.Load(ctx, id)
	if err != nil {
		return is, err
	}
	expected := is.Version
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
	is.UpdatedAt = s.now()
	err = save(ctx, s.Store, &is, expected, "update", eventstore.Change{Type: EventUpdated, Data: is.data()})
	return is, err
}

// SetStatus moves an issue through its lifecycle; resolving records the resolution.
func (s *Service) SetStatus(ctx context.Context, id, status, resolution string) (Issue, error) {
	if !validStatus(status) {
		return Issue{}, problem.Validation(map[string]string{"status": "oneof"})
	}
	if len([]rune(resolution)) > 4000 {
		return Issue{}, problem.Validation(map[string]string{"resolution": "max"})
	}
	is, err := s.Load(ctx, id)
	if err != nil || is.Status == status {
		return is, err
	}
	expected, from := is.Version, is.Status
	is.Status, is.UpdatedAt = status, s.now()
	is.ResolvedAt = nil
	if status == StatusResolved {
		is.Resolution, is.ResolvedAt = resolution, &is.UpdatedAt
	}
	if status == StatusInProgress && is.AssigneeID == "" {
		is.AssigneeID = principal.FromContext(ctx).ID
	}
	d := is.data()
	d.From = from
	err = save(ctx, s.Store, &is, expected, "status_change", eventstore.Change{Type: EventStatusChanged, Data: d})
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
	d := bson.D{}
	for _, kv := range [][2]string{{"site_id", f.Site}, {"item_id", f.ItemID}, {"status", f.Status}, {"project_id", f.Project}} {
		if kv[1] != "" {
			d = append(d, bson.E{Key: kv[0], Value: kv[1]})
		}
	}
	if e := item.ScopeFilter(f.Scope, "site_id", "project_id", "item_id"); e.Key != "" {
		d = append(d, e)
	}
	out, err := store.Page[Issue](ctx, s.Store.Issues, d, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}
