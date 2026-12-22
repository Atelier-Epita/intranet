package production

import (
	"context"

	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// ProjectInput is the project created from an order.
type ProjectInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	SiteID      string `json:"site_id"`
	CustomerID  string `json:"customer_id,omitempty"`
	OrderID     string `json:"order_id,omitempty"`
}

// NeedInput is a need added to a project (a blank to buy again after a failure).
type NeedInput struct {
	Kind        string  `json:"kind"`
	Description string  `json:"description"`
	Quantity    float64 `json:"quantity"`
	Unit        string  `json:"unit"`
}

// Projects creates and removes projects and their needs on behalf of the caller.
type Projects interface {
	Create(ctx context.Context, in ProjectInput) (string, error)
	Delete(ctx context.Context, id string) error
	CreateNeed(ctx context.Context, projectID string, in NeedInput) (string, error)
}

// Service handles production items and tasks.
type Service struct {
	Store    *store.Store
	Orders   *order.Service
	Projects Projects
	// PublicURL is the base URL encoded in the QR code of the labels.
	PublicURL string
	Clock     clock.Func
	// Codes generates item codes (random by default; replaced in tests).
	Codes func() string
}

func (s *Service) newCode() string {
	if s.Codes != nil {
		return s.Codes()
	}
	return NewCode()
}

// Data is the payload of the sales.item.* and sales.task.* events.
type Data struct {
	OrderID   string `json:"order_id"`
	SiteID    string `json:"site_id"`
	ProjectID string `json:"project_id,omitempty"`
	ItemID    string `json:"item_id,omitempty"`
	TaskID    string `json:"task_id,omitempty"`
	Status    string `json:"status,omitempty"`
	Count     int    `json:"count,omitempty"`
}

func itemNotFound() error { return problem.NotFound("item_not_found", "production item not found") }
func taskNotFound() error { return problem.NotFound("task_not_found", "task not found") }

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

// itemEvent returns the event sales.item.<name> about it, with data completed by its IDs.
func itemEvent(name string, it Item, data Data) docstore.Event {
	data.OrderID, data.SiteID, data.ProjectID, data.ItemID = it.OrderID, it.SiteID, it.ProjectID, it.ID
	return docstore.Event{Type: "sales.item." + name, Subject: it.ID, Site: it.SiteID, Data: data}
}

func (s *Service) effect(ctx context.Context, name, action string, it Item, data Data) docstore.Effects {
	return s.Store.Effect(ctx, itemEvent(name, it, data), action, it.ARN().String())
}

func (s *Service) taskEffect(ctx context.Context, name, action string, t Task, data Data) docstore.Effects {
	data.OrderID, data.SiteID, data.ProjectID, data.ItemID, data.TaskID = t.OrderID, t.SiteID, t.ProjectID, t.ItemID, t.ID
	return s.Store.Effect(ctx, docstore.Event{Type: "sales.task." + name, Subject: t.ID, Site: t.SiteID, Data: data}, action, t.ARN().String())
}

// insert stores new items and tasks with history entries, within the transaction in ctx.
func (s *Service) insert(ctx context.Context, items []Item, tasks []Task, evs []Event) error {
	if err := store.Insert(ctx, s.Store.Items, items...); err != nil {
		return err
	}
	if err := store.Insert(ctx, s.Store.Tasks, tasks...); err != nil {
		return err
	}
	return store.Insert(ctx, s.Store.ItemEvents, evs...)
}

// itemsBy reads the items whose field key (order_id, parent_id) is value.
func (s *Service) itemsBy(ctx context.Context, key, value string) ([]Item, error) {
	return store.Find[Item](ctx, s.Store.Items, store.By(key, value))
}

// tasksBy reads the tasks whose field key (order_id, item_id) is value.
func (s *Service) tasksBy(ctx context.Context, key, value string) ([]Task, error) {
	return store.Find[Task](ctx, s.Store.Tasks, store.By(key, value))
}

func (s *Service) event(ctx context.Context, orderID, itemID, taskID, action string, detail map[string]string) Event {
	return Event{ID: ids.New(), OrderID: orderID, ItemID: itemID, TaskID: taskID, Actor: principal.FromContext(ctx).ID,
		Action: action, Detail: detail, At: s.Clock.Now()}
}

// withNewCodes runs fn, which creates items, again after a collision of their random codes (40 bits
// make one very unlikely).
func withNewCodes(fn func() error) error {
	var err error
	for range 4 {
		if err = fn(); err == nil || problem.From(err).Code != "item_exists" {
			break
		}
	}
	return err
}
