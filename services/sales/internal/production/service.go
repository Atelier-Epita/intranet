package production

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// ProjectInput is the project created from an order.
type ProjectInput struct {
	Name        string
	Description string
	SiteID      string
	CustomerID  string
	OrderID     string
}

// NeedInput is a need added to a project (a blank to buy again after a failure).
type NeedInput struct {
	Kind        string
	Description string
	Quantity    float64
	Unit        string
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
	Catalog  *catalog.Service
	Projects Projects
	// PublicURL is the base URL encoded in the QR code of the labels.
	PublicURL string
	Now       func() time.Time
	// Codes generates item codes (random by default; replaced in tests).
	Codes func() string
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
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
	it, found, err := store.Get[Item](ctx, s.Store.Items, store.ByID(id))
	switch {
	case err != nil:
		return it, store.Unavailable(err)
	case !found:
		return it, itemNotFound()
	}
	return it, nil
}

// ByCode reads the item with a scanned or typed code.
func (s *Service) ByCode(ctx context.Context, code string) (Item, error) {
	if !IsCode(code) {
		return Item{}, itemNotFound()
	}
	it, found, err := store.Get[Item](ctx, s.Store.Items, bson.D{{Key: "code", Value: NormalizeCode(code)}})
	switch {
	case err != nil:
		return it, store.Unavailable(err)
	case !found:
		return it, itemNotFound()
	}
	return it, nil
}

// Task reads a task.
func (s *Service) Task(ctx context.Context, id string) (Task, error) {
	if !ids.Valid(id) {
		return Task{}, taskNotFound()
	}
	t, found, err := store.Get[Task](ctx, s.Store.Tasks, store.ByID(id))
	switch {
	case err != nil:
		return t, store.Unavailable(err)
	case !found:
		return t, taskNotFound()
	}
	return t, nil
}

func (s *Service) event(ctx context.Context, orderID, itemID, taskID, action string, detail map[string]string) Event {
	return Event{ID: ids.New(), OrderID: orderID, ItemID: itemID, TaskID: taskID, Actor: principal.FromContext(ctx).ID,
		Action: action, Detail: detail, At: s.now()}
}

// insertEvents appends history entries within the transaction in ctx.
func (s *Service) insertEvents(ctx context.Context, evs []Event) error {
	if len(evs) == 0 {
		return nil
	}
	docs := make([]any, len(evs))
	for i, e := range evs {
		docs[i] = e
	}
	if _, err := s.Store.ItemEvents.InsertMany(ctx, docs); err != nil {
		return fmt.Errorf("store: insert history: %w", err)
	}
	return nil
}

func (s *Service) insertItems(ctx context.Context, items []Item, tasks []Task) error {
	if len(items) > 0 {
		docs := make([]any, len(items))
		for i, it := range items {
			docs[i] = it
		}
		if _, err := s.Store.Items.InsertMany(ctx, docs); err != nil {
			return insertError(err)
		}
	}
	if len(tasks) > 0 {
		docs := make([]any, len(tasks))
		for i, t := range tasks {
			docs[i] = t
		}
		if _, err := s.Store.Tasks.InsertMany(ctx, docs); err != nil {
			return insertError(err)
		}
	}
	return nil
}

func insertError(err error) error {
	if mongox.IsDuplicate(err) {
		return store.ErrDuplicate
	}
	return fmt.Errorf("store: insert production: %w", err)
}

func audits(ctx context.Context, action string, resources ...string) []audit.Record {
	out := make([]audit.Record, len(resources))
	for i, r := range resources {
		out[i] = store.Record(ctx, action, r)
	}
	return out
}

// write runs fn in a transaction and maps store errors to problems.
func (s *Service) write(ctx context.Context, what string, fn func(ctx context.Context) (store.Effects, error)) error {
	return store.WriteError(what, s.Store.Tx(ctx, fn))
}
