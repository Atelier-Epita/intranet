package maintenance

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
)

// Items loads items.
type Items interface {
	Load(ctx context.Context, id string) (item.Item, error)
}

// Service handles plans and tasks.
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

var (
	errNotFound     = problem.NotFound("plan_not_found", "maintenance plan not found")
	errTaskNotFound = problem.NotFound("task_not_found", "maintenance task not found")
	errConcurrent   = problem.Conflict("concurrent_modification", "plan was modified concurrently, retry")
)

func unavailable(err error) error {
	return problem.Unavailable("maintenance store unavailable").Wrap(err)
}

// Load returns a live plan.
func (s *Service) Load(ctx context.Context, id string) (Plan, error) {
	pl, found, err := store.Get[Plan](ctx, s.Store.Plans, id)
	switch {
	case err != nil:
		return pl, unavailable(err)
	case !found || pl.DeletedAt != nil:
		return pl, errNotFound
	}
	return pl, nil
}

func (s *Service) save(ctx context.Context, pl *Plan, expected int64, action string, changes ...eventstore.Change) error {
	pl.UpdatedAt = s.now()
	rec := store.Record(ctx, "inventory.maintenance."+action, ARN(pl.SiteID, pl.ID).String()).
		WithRef("item", item.ARN(pl.SiteID, pl.ItemID).String())
	v, err := s.Store.Events.Save(ctx, eventstore.Commit{
		AggregateType: "maintenance_plan", AggregateID: pl.ID, Site: pl.SiteID, ExpectedVersion: expected,
		Changes: changes, State: pl, StateColl: s.Store.Plans, Audit: []audit.Record{rec},
	})
	if errors.Is(err, eventstore.ErrConcurrency) {
		return errConcurrent
	}
	if err != nil {
		return unavailable(err)
	}
	pl.Version = v
	return nil
}

// Create adds a plan on a live item; the first periodic task is due EveryDays after StartAt.
func (s *Service) Create(ctx context.Context, in Input) (Plan, error) {
	if err := in.Validate(); err != nil {
		return Plan{}, err
	}
	it, err := s.Items.Load(ctx, in.ItemID)
	if err != nil || it.DeletedAt != nil {
		if err == nil || problem.From(err).Status == 404 {
			err = problem.Validation(map[string]string{"item_id": "not_found"})
		}
		return Plan{}, err
	}
	now := s.now()
	pl := Plan{ID: eventstore.NewID(), ItemID: it.ID, SiteID: it.SiteID, ProjectID: it.ProjectID,
		Title: strings.TrimSpace(in.Title), Description: in.Description, EveryDays: in.EveryDays, EveryUses: in.EveryUses,
		AssigneeID: in.AssigneeID, Active: true, StartAt: now, LastDoneUses: it.UseCount, CreatedAt: now}
	if in.StartAt != nil {
		pl.StartAt = in.StartAt.UTC()
	}
	pl.NextDueAt = pl.nextDue()
	err = s.save(ctx, &pl, 0, "plan_create", eventstore.Change{Type: EventPlanCreated, Data: pl.data()})
	return pl, err
}

// Update changes a plan; the next due date is recomputed.
func (s *Service) Update(ctx context.Context, id string, p Patch) (Plan, error) {
	pl, err := s.Load(ctx, id)
	if err != nil {
		return pl, err
	}
	expected := pl.Version
	if err := p.apply(&pl); err != nil {
		return pl, err
	}
	pl.NextDueAt = pl.nextDue()
	err = s.save(ctx, &pl, expected, "plan_update", eventstore.Change{Type: EventPlanUpdated, Data: pl.data()})
	return pl, err
}

// Delete removes a plan (soft delete; its history stays in the item history).
func (s *Service) Delete(ctx context.Context, id string) error {
	pl, err := s.Load(ctx, id)
	if err != nil {
		return err
	}
	expected, now := pl.Version, s.now()
	pl.DeletedAt, pl.Active, pl.NextDueAt, pl.OpenTask = &now, false, nil, nil
	return s.save(ctx, &pl, expected, "plan_delete", eventstore.Change{Type: EventPlanDeleted, Data: pl.data()})
}

// Filter narrows plan and task lists.
type Filter struct {
	Site     string
	ItemID   string
	Assignee string
	Scope    authzclient.Scope
}

func (f Filter) bson() bson.D {
	d := mongox.NotDeleted(bson.D{})
	for _, kv := range [][2]string{{"site_id", f.Site}, {"item_id", f.ItemID}, {"assignee_id", f.Assignee}} {
		if kv[1] != "" {
			d = append(d, bson.E{Key: kv[0], Value: kv[1]})
		}
	}
	if e := item.ScopeFilter(f.Scope, "site_id", "project_id", "item_id"); e.Key != "" {
		d = append(d, e)
	}
	return d
}

// List returns up to limit plans after the given ID.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Plan, error) {
	out, err := store.Page[Plan](ctx, s.Store.Plans, f.bson(), after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}
