package production

import (
	"context"
	"log/slog"
	"sync/atomic"

	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
	"github.com/Atelier-Epita/intranet/services/projects/internal/work"
)

// Sales reads what has to be produced for an order, as the caller in ctx.
type Sales interface {
	Plan(ctx context.Context, orderID string) (Plan, error)
}

// Needs adds needs to projects (a blank to buy again after a failure).
type Needs interface {
	CreateNeed(ctx context.Context, p project.Project, in work.NeedPatch) (work.Need, error)
}

// Service handles the production of the projects.
type Service struct {
	Store *store.Store
	Sales Sales
	Needs Needs
	// PublicURL is the base URL encoded in the QR code of the labels.
	PublicURL string
	Log       *slog.Logger
	Clock     clock.Func
	// Codes generates item codes (random by default; replaced in tests).
	Codes func() string

	imported atomic.Bool
}

func (s *Service) newCode() string {
	if s.Codes != nil {
		return s.Codes()
	}
	return NewCode()
}

// Data is the payload of the projects.item.*, projects.task.* and projects.design.* events.
type Data struct {
	OrderID   string `json:"order_id,omitempty"`
	SiteID    string `json:"site_id"`
	ProjectID string `json:"project_id"`
	ItemID    string `json:"item_id,omitempty"`
	TaskID    string `json:"task_id,omitempty"`
	Status    string `json:"status,omitempty"`
	Count     int    `json:"count,omitempty"`
}

func itemNotFound() error { return problem.NotFound("item_not_found", "production item not found") }
func taskNotFound() error { return problem.NotFound("task_not_found", "task not found") }
func inactive() error {
	return problem.Conflict("item_inactive", "the item is failed or cancelled")
}

// Item reads an item.
func (s *Service) Item(ctx context.Context, id string) (Item, error) {
	if !ids.Valid(id) {
		return Item{}, itemNotFound()
	}
	return store.Load[Item](ctx, s.Store.Items, mongox.ByID(id), itemNotFound())
}

// ByCode reads the item with a scanned or typed code.
func (s *Service) ByCode(ctx context.Context, code string) (Item, error) {
	if !IsCode(code) {
		return Item{}, itemNotFound()
	}
	return store.Load[Item](ctx, s.Store.Items, store.By("code", NormalizeCode(code)), itemNotFound())
}

// Task reads a task.
func (s *Service) Task(ctx context.Context, id string) (Task, error) {
	if !ids.Valid(id) {
		return Task{}, taskNotFound()
	}
	return store.Load[Task](ctx, s.Store.Tasks, mongox.ByID(id), taskNotFound())
}

// itemEvent returns the event projects.item.<name> about it, with data completed by its IDs.
func itemEvent(name string, it Item, data Data) docstore.Event {
	data.OrderID, data.SiteID, data.ProjectID, data.ItemID = it.OrderID, it.SiteID, it.ProjectID, it.ID
	return docstore.Event{Type: "projects.item." + name, Subject: it.ID, Site: it.SiteID, Data: data}
}

func (s *Service) effect(ctx context.Context, name, action string, it Item, data Data) docstore.Effects {
	return s.Store.Effect(ctx, itemEvent(name, it, data), "projects.item."+action, it.ARN().String())
}

func (s *Service) taskEffect(ctx context.Context, name, action string, t Task, data Data) docstore.Effects {
	data.OrderID, data.SiteID, data.ProjectID, data.ItemID, data.TaskID = t.OrderID, t.SiteID, t.ProjectID, t.ItemID, t.ID
	return s.Store.Effect(ctx, docstore.Event{Type: "projects.task." + name, Subject: t.ID, Site: t.SiteID, Data: data},
		"projects.task."+action, t.ARN().String())
}

// projectEffect is about the whole production of a project.
func (s *Service) projectEffect(ctx context.Context, event, action string, st State, count int) docstore.Effects {
	return s.Store.Effect(ctx, docstore.Event{Type: event, Subject: st.ID, Site: st.SiteID,
		Data: Data{OrderID: st.OrderID, SiteID: st.SiteID, ProjectID: st.ID, Count: count}},
		action, project.Project{ID: st.ID, SiteID: st.SiteID}.ARN().String())
}

// write runs fn on the production of a project whose order still accepts changes. It then recomputes
// the statuses, stores what fn changed and publishes the new summary, all in one transaction.
func (s *Service) write(ctx context.Context, projectID string, fn func(ctx context.Context, c *change) (docstore.Effects, error)) error {
	return s.transact(ctx, projectID, func(ctx context.Context, c *change) (docstore.Effects, error) {
		if c.state.Locked() {
			return docstore.Effects{}, orderLocked()
		}
		return fn(ctx, c)
	})
}

// transact is write without the check of the order. fn runs again after a conflict with another
// change, or after a collision of the random item codes (40 bits make one very unlikely).
func (s *Service) transact(ctx context.Context, projectID string, fn func(ctx context.Context, c *change) (docstore.Effects, error)) error {
	if err := s.importPending(ctx, projectID); err != nil {
		return err
	}
	return s.transactNow(ctx, projectID, fn)
}

func (s *Service) transactNow(ctx context.Context, projectID string, fn func(ctx context.Context, c *change) (docstore.Effects, error)) error {
	var err error
	for range 4 {
		err = s.Store.Write(ctx, ItemType, func(ctx context.Context) (docstore.Effects, error) {
			st, err := s.lock(ctx, projectID)
			if err != nil {
				return docstore.Effects{}, err
			}
			c := s.newChange(ctx, st)
			eff, err := fn(ctx, c)
			if err != nil {
				return docstore.Effects{}, err
			}
			changed, err := c.commit(ctx)
			if err != nil || !changed {
				return eff, err
			}
			sum, err := s.summary(ctx, st)
			eff.Events = append(eff.Events, docstore.Event{Type: EventUpdated, Subject: st.ID, Site: st.SiteID, Data: sum})
			return eff, err
		})
		if err == nil || problem.From(err).Code != "item_exists" {
			break
		}
	}
	return err
}
