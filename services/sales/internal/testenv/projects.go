package testenv

import (
	"context"
	"sync"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/purchasing"
	"github.com/Atelier-Epita/intranet/services/sales/internal/stock"
)

// Projects is a fake projects service: it records the calls and can fail.
type Projects struct {
	mu      sync.Mutex
	Created []order.ProjectInput
	IDs     []string
	Synced  []string
	Deleted []string
	Needs   []NeedCall
	// Made holds the production items by project.
	Made map[string][]purchasing.Item
	// FailNeed, Fail and FailSync make the next need, project or sync fail with this error.
	FailNeed, Fail, FailSync error
	// FailItems makes every reading of items fail.
	FailItems error
	// OnSync runs during a sync, before the order knows its project.
	OnSync func(project string)
}

// NeedCall is a need created in a project.
type NeedCall struct {
	ProjectID string
	stock.NeedInput
}

func take(err *error) error {
	e := *err
	*err = nil
	return e
}

// CreateNeed implements stock.Projects.
func (p *Projects) CreateNeed(_ context.Context, project string, in stock.NeedInput) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := take(&p.FailNeed); err != nil {
		return "", err
	}
	p.Needs = append(p.Needs, NeedCall{ProjectID: project, NeedInput: in})
	return ids.New(), nil
}

// Create implements order.Projects.
func (p *Projects) Create(_ context.Context, in order.ProjectInput) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := take(&p.Fail); err != nil {
		return "", err
	}
	id := ids.New()
	p.Created, p.IDs = append(p.Created, in), append(p.IDs, id)
	return id, nil
}

// SyncProduction implements order.Projects.
func (p *Projects) SyncProduction(_ context.Context, id string) error {
	p.mu.Lock()
	err, hook := take(&p.FailSync), p.OnSync
	p.Synced = append(p.Synced, id)
	p.mu.Unlock()
	if hook != nil {
		hook(id)
	}
	return err
}

// Delete implements order.Projects.
func (p *Projects) Delete(_ context.Context, id string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Deleted = append(p.Deleted, id)
	return nil
}

// SetItems sets the production items of a project.
func (p *Projects) SetItems(project string, items ...purchasing.Item) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.Made == nil {
		p.Made = map[string][]purchasing.Item{}
	}
	p.Made[project] = items
}

// Items implements purchasing.Projects.
func (p *Projects) Items(_ context.Context, project string) ([]purchasing.Item, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.Made[project], p.FailItems
}

// Item implements purchasing.Projects.
func (p *Projects) Item(_ context.Context, id string) (purchasing.Item, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, items := range p.Made {
		for _, it := range items {
			if it.ID == id {
				return it, p.FailItems
			}
		}
	}
	return purchasing.Item{}, problem.NotFound("item_not_found", "item not found")
}
