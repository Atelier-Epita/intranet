package maintenance

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
)

// Service handles plans and tasks.
type Service struct {
	Store *store.Store
	Items *item.Service
	Clock clock.Func
}

var (
	errNotFound     = problem.NotFound("plan_not_found", "maintenance plan not found")
	errTaskNotFound = problem.NotFound("task_not_found", "maintenance task not found")
	errConcurrent   = problem.Conflict("concurrent_modification", "plan was modified concurrently, retry")
)

// unavailable converts a store error (nil stays nil).
func unavailable(err error) error {
	if err == nil {
		return nil
	}
	return problem.Unavailable("maintenance store unavailable").Wrap(err)
}

// Load returns a live plan.
func (s *Service) Load(ctx context.Context, id string) (Plan, error) {
	return store.Load[Plan](ctx, s.Store.Plans, mongox.NotDeleted(mongox.ByID(id)), errNotFound, unavailable)
}

// save commits an event and the new state against the version of pl, then updates that version.
func (s *Service) save(ctx context.Context, pl *Plan, action, event string, data any) error {
	pl.UpdatedAt = s.Clock.Now()
	rec := s.Store.Record(ctx, "inventory.maintenance."+action, ARN(pl.SiteID, pl.ID).String()).
		WithRef("item", item.ARN(pl.SiteID, pl.ItemID).String())
	v, err := s.Store.Events.Save(ctx, eventstore.Commit{
		AggregateType: "maintenance_plan", AggregateID: pl.ID, Site: pl.SiteID, ExpectedVersion: pl.Version,
		Changes: []eventstore.Change{{Type: event, Data: data}}, State: pl, StateColl: s.Store.Plans, Audit: []audit.Record{rec},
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
		if err == nil || problem.From(err).Status == http.StatusNotFound {
			err = problem.Validation(map[string]string{"item_id": "not_found"})
		}
		return Plan{}, err
	}
	now := s.Clock.Now()
	pl := Plan{ID: eventstore.NewID(), ItemID: it.ID, SiteID: it.SiteID, ProjectID: it.ProjectID,
		Title: strings.TrimSpace(in.Title), Description: in.Description, EveryDays: in.EveryDays, EveryUses: in.EveryUses,
		AssigneeID: in.AssigneeID, Active: true, StartAt: now, LastDoneUses: it.UseCount, CreatedAt: now}
	if in.StartAt != nil {
		pl.StartAt = in.StartAt.UTC()
	}
	pl.NextDueAt = pl.nextDue()
	err = s.save(ctx, &pl, "plan_create", EventPlanCreated, pl.data())
	return pl, err
}

// Update changes a plan; the next due date is recomputed.
func (s *Service) Update(ctx context.Context, id string, p Patch) (Plan, error) {
	pl, err := s.Load(ctx, id)
	if err != nil {
		return pl, err
	}
	if err := p.apply(&pl); err != nil {
		return pl, err
	}
	pl.NextDueAt = pl.nextDue()
	err = s.save(ctx, &pl, "plan_update", EventPlanUpdated, pl.data())
	return pl, err
}

// Delete removes a plan (soft delete; its history stays in the item history).
func (s *Service) Delete(ctx context.Context, id string) error {
	pl, err := s.Load(ctx, id)
	if err != nil {
		return err
	}
	now := s.Clock.Now()
	pl.DeletedAt, pl.Active, pl.NextDueAt, pl.OpenTask = &now, false, nil, nil
	return s.save(ctx, &pl, "plan_delete", EventPlanDeleted, pl.data())
}

// Filter narrows plan and task lists.
type Filter struct {
	Site     string
	ItemID   string
	Assignee string
	Scope    authzclient.Scope
}

func (f Filter) bson() bson.D {
	d := store.Where("site_id", f.Site, "item_id", f.ItemID, "assignee_id", f.Assignee)
	return store.InScope(mongox.NotDeleted(d), f.Scope, "site_id", "project_id", "item_id")
}

// List returns up to limit plans after the given ID.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Plan, error) {
	out, err := mongox.Page[Plan](ctx, s.Store.Plans, f.bson(), after, limit)
	return out, unavailable(err)
}
