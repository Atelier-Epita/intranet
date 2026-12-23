package order

import (
	"context"
	"errors"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// LineProgress is the production progress of one line.
type LineProgress struct {
	Items int `bson:"items" json:"items"`
	Done  int `bson:"done" json:"done"`
}

// Production mirrors the progress of the project of an order; the project owns it.
type Production struct {
	ProjectID  string `bson:"project_id" json:"-"`
	Items      int    `bson:"items" json:"items"`
	Done       int    `bson:"done" json:"done"`
	Percent    int    `bson:"percent" json:"percent"`
	Waiting    int    `bson:"waiting" json:"waiting"`
	InProgress int    `bson:"in_progress" json:"in_progress"`
	Failed     int    `bson:"failed" json:"failed"`
	// Blocked counts the failed items nothing replaces, OpenTasks the unfinished tasks of the order
	// and of the groups.
	Blocked   int                     `bson:"blocked,omitempty" json:"blocked"`
	OpenTasks int                     `bson:"open_tasks,omitempty" json:"open_tasks"`
	Lines     map[string]LineProgress `bson:"lines" json:"lines"`
	Sequence  int64                   `bson:"sequence,omitempty" json:"-"`
	UpdatedAt time.Time               `bson:"updated_at" json:"updated_at"`
}

// newer reports whether p was sent after an event of the same project: by the sequence of the
// project, or by the time of the events without one.
func (p *Production) newer(sequence int64, at time.Time) bool {
	if p.Sequence > 0 && sequence > 0 {
		return p.Sequence > sequence
	}
	return at.Before(p.UpdatedAt)
}

// Complete reports whether everything is produced: all items, none missing, and no task left.
func (p *Production) Complete() bool {
	return p != nil && p.Items > 0 && p.Percent >= 100 && p.Blocked == 0 && p.OpenTasks == 0
}

// Mirror returns the production of o, nil while it has no project.
func (o Order) Mirror() *Production {
	if o.ProjectID == "" {
		return nil
	}
	return o.Production
}

// ProductionEvent is the data of projects.production.updated; At is the time of the event.
type ProductionEvent struct {
	ProjectID  string                  `json:"project_id"`
	OrderID    string                  `json:"order_id"`
	Items      int                     `json:"items"`
	Done       int                     `json:"done"`
	Percent    int                     `json:"percent"`
	Waiting    int                     `json:"waiting"`
	InProgress int                     `json:"in_progress"`
	Failed     int                     `json:"failed"`
	Blocked    int                     `json:"blocked"`
	OpenTasks  int                     `json:"open_tasks"`
	Lines      map[string]LineProgress `json:"lines"`
	Sequence   int64                   `json:"sequence"`
	At         time.Time               `json:"-"`
}

// SyncProduction mirrors the production of the project of an order. An order in production becomes
// ready when it is complete and goes back when it no longer is. Older events, unknown orders and other projects are
// ignored; an event may come before the order knows its project.
func (s *Service) SyncProduction(ctx context.Context, e ProductionEvent) error {
	if !ids.Valid(e.OrderID) {
		return nil
	}
	at := e.At.Truncate(time.Millisecond) // the precision of the store
	_, err := s.mutateWith(ctx, e.OrderID, func(o *Order) (write, error) {
		w, prev := write{action: "sync_production"}, o.Production
		if o.ProjectID != "" && o.ProjectID != e.ProjectID {
			return w, errSkip
		}
		if prev != nil && prev.ProjectID == e.ProjectID && prev.newer(e.Sequence, at) {
			return w, errSkip
		}
		o.Production = &Production{ProjectID: e.ProjectID, Items: e.Items, Done: e.Done, Percent: e.Percent, Waiting: e.Waiting,
			InProgress: e.InProgress, Failed: e.Failed, Blocked: e.Blocked, OpenTasks: e.OpenTasks, Lines: e.Lines, Sequence: e.Sequence, UpdatedAt: at}
		if o.ProjectID == "" {
			return w, nil
		}
		switch {
		case o.Status == StatusInProduction && o.Production.Complete():
			o.Status, w.event = StatusReady, "status_changed"
		case o.Status == StatusReady && prev.Complete() && !o.Production.Complete():
			o.Status, w.event = StatusInProduction, "status_changed"
		}
		return w, nil
	})
	if errors.Is(err, errSkip) || problem.From(err).Code == "order_not_found" {
		return nil
	}
	return err
}

// ProjectInput is the project to create for an order.
type ProjectInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	SiteID      string `json:"site_id"`
	CustomerID  string `json:"customer_id,omitempty"`
	OrderID     string `json:"order_id"`
	PresetID    string `json:"preset_id,omitempty"`
}

// Projects creates the project of an order on behalf of the caller. SyncProduction makes the
// project read the plan of the order and create its items.
type Projects interface {
	Create(ctx context.Context, in ProjectInput) (string, error)
	SyncProduction(ctx context.Context, id string) error
	Delete(ctx context.Context, id string) error
}

func (o Order) projectable() error {
	switch {
	case o.ProjectID != "":
		return problem.Conflict("project_exists", "the order already has a project")
	case !o.CanProduce():
		return problem.Conflict("order_not_confirmed", "only confirmed orders can be produced")
	}
	return nil
}

// CreateProject creates the project of a confirmed order and its production, in the name of the
// caller. A confirmed order moves to in_production. The project does not outlive a failure.
func (s *Service) CreateProject(ctx context.Context, o Order, presetID string) (Order, error) {
	if presetID != "" && !ids.Valid(presetID) {
		return o, problem.Validation(map[string]string{"preset_id": "invalid"})
	}
	if err := o.projectable(); err != nil {
		return o, err
	}
	id, err := s.Projects.Create(ctx, ProjectInput{Name: o.Title(200), SiteID: o.SiteID, CustomerID: o.CustomerID, OrderID: o.ID,
		PresetID: presetID, Description: "Projet créé depuis la commande " + o.Number})
	if err != nil {
		return o, err
	}
	out := o
	if err = s.Projects.SyncProduction(ctx, id); err == nil {
		out, err = s.mutate(context.WithoutCancel(ctx), o.ID, write{action: "create_project", event: "project_created"}, func(o *Order) error {
			if err := o.projectable(); err != nil {
				return err
			}
			o.ProjectID = id
			if o.Status == StatusConfirmed {
				o.Status = StatusInProduction
			}
			if o.Production != nil && o.Production.ProjectID != id {
				o.Production = nil // left by a project whose creation failed
			}
			return nil
		})
	}
	if err != nil {
		// Best effort: a project the order does not know must not stay.
		_ = s.Projects.Delete(context.WithoutCancel(ctx), id)
		return o, err
	}
	return out, nil
}
