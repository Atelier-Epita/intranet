// Package maintenance implements periodic maintenance plans (every N days and/or every N uses)
// and the tasks they generate.
package maintenance

import (
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Event types published on inventory.maintenance.v1.
const (
	EventPlanCreated   = "inventory.maintenance.plan_created"
	EventPlanUpdated   = "inventory.maintenance.plan_updated"
	EventPlanDeleted   = "inventory.maintenance.plan_deleted"
	EventTaskDue       = "inventory.maintenance.task_due"
	EventTaskCompleted = "inventory.maintenance.task_completed"
)

// Task due reasons.
const (
	ReasonDays = "jours"
	ReasonUses = "utilisations"
)

// Task is the open task of a plan.
type Task struct {
	ID        string    `bson:"id" json:"id"`
	DueAt     time.Time `bson:"due_at" json:"due_at"`
	Reason    string    `bson:"reason" json:"reason"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
}

// Plan is the current-state document of a maintenance plan.
type Plan struct {
	ID           string     `bson:"_id" json:"id"`
	Version      int64      `bson:"version" json:"version"`
	ItemID       string     `bson:"item_id" json:"item_id"`
	SiteID       string     `bson:"site_id" json:"site_id"`
	ProjectID    string     `bson:"project_id,omitempty" json:"project_id,omitempty"`
	Title        string     `bson:"title" json:"title"`
	Description  string     `bson:"description,omitempty" json:"description,omitempty"`
	EveryDays    int        `bson:"every_days" json:"every_days"`
	EveryUses    int        `bson:"every_uses" json:"every_uses"`
	AssigneeID   string     `bson:"assignee_id,omitempty" json:"assignee_id,omitempty"`
	Active       bool       `bson:"active" json:"active"`
	StartAt      time.Time  `bson:"start_at" json:"start_at"`
	LastDoneAt   *time.Time `bson:"last_done_at,omitempty" json:"last_done_at,omitempty"`
	LastDoneUses int64      `bson:"last_done_uses" json:"last_done_uses"`
	NextDueAt    *time.Time `bson:"next_due_at,omitempty" json:"next_due_at,omitempty"`
	OpenTask     *Task      `bson:"open_task,omitempty" json:"open_task,omitempty"`
	CreatedAt    time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time  `bson:"updated_at" json:"updated_at"`
	DeletedAt    *time.Time `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}

// Input describes a plan to create.
type Input struct {
	ItemID      string     `json:"item_id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	EveryDays   int        `json:"every_days"`
	EveryUses   int        `json:"every_uses"`
	AssigneeID  string     `json:"assignee_id"`
	StartAt     *time.Time `json:"start_at"`
}

// Patch is a partial plan update; nil fields are unchanged.
type Patch struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	EveryDays   *int    `json:"every_days"`
	EveryUses   *int    `json:"every_uses"`
	AssigneeID  *string `json:"assignee_id"`
	Active      *bool   `json:"active"`
}

// PlanData is the payload of plan_created and plan_updated.
type PlanData struct {
	ItemID     string `bson:"item_id" json:"item_id"`
	Title      string `bson:"title" json:"title"`
	EveryDays  int    `bson:"every_days" json:"every_days"`
	EveryUses  int    `bson:"every_uses" json:"every_uses"`
	AssigneeID string `bson:"assignee_id,omitempty" json:"assignee_id,omitempty"`
	Active     bool   `bson:"active" json:"active"`
}

// TaskData is the payload of task_due and task_completed.
type TaskData struct {
	ItemID      string    `bson:"item_id" json:"item_id"`
	TaskID      string    `bson:"task_id" json:"task_id"`
	DueAt       time.Time `bson:"due_at" json:"due_at"`
	Reason      string    `bson:"reason" json:"reason"`
	AssigneeID  string    `bson:"assignee_id,omitempty" json:"assignee_id,omitempty"`
	CompletedBy string    `bson:"completed_by,omitempty" json:"completed_by,omitempty"`
	Notes       string    `bson:"notes,omitempty" json:"notes,omitempty"`
}

// ARN returns the resource identifier of a plan.
func ARN(site, id string) arn.ARN { return arn.New("inventory", site, "maintenance", id) }

func check(f map[string]string, ok bool, field, tag string) {
	if !ok {
		f[field] = tag
	}
}

func validTitle(s string) bool { s = strings.TrimSpace(s); return s != "" && len([]rune(s)) <= 200 }

func schedule(f map[string]string, days, uses int) {
	check(f, days >= 0 && days <= 3650, "every_days", "range")
	check(f, uses >= 0 && uses <= 100000, "every_uses", "range")
	check(f, days > 0 || uses > 0, "every_days", "required")
}

func result(f map[string]string) error {
	if len(f) == 0 {
		return nil
	}
	return problem.Validation(f)
}

// Validate checks an input.
func (in Input) Validate() error {
	f := map[string]string{}
	check(f, in.ItemID != "" && len(in.ItemID) <= 64, "item_id", "required")
	check(f, validTitle(in.Title), "title", "required")
	check(f, len([]rune(in.Description)) <= 4000, "description", "max")
	check(f, len(in.AssigneeID) <= 64, "assignee_id", "max")
	schedule(f, in.EveryDays, in.EveryUses)
	return result(f)
}

func (p Patch) apply(pl *Plan) error {
	f := map[string]string{}
	if p.Title != nil {
		check(f, validTitle(*p.Title), "title", "required")
		pl.Title = strings.TrimSpace(*p.Title)
	}
	if p.Description != nil {
		check(f, len([]rune(*p.Description)) <= 4000, "description", "max")
		pl.Description = *p.Description
	}
	if p.AssigneeID != nil {
		check(f, len(*p.AssigneeID) <= 64, "assignee_id", "max")
		pl.AssigneeID = *p.AssigneeID
	}
	if p.EveryDays != nil {
		pl.EveryDays = *p.EveryDays
	}
	if p.EveryUses != nil {
		pl.EveryUses = *p.EveryUses
	}
	if p.Active != nil {
		pl.Active = *p.Active
	}
	schedule(f, pl.EveryDays, pl.EveryUses)
	return result(f)
}

// nextDue returns the next periodic due date, or nil without a day period or with an open task.
func (pl Plan) nextDue() *time.Time {
	if pl.EveryDays <= 0 || pl.OpenTask != nil || !pl.Active {
		return nil
	}
	base := pl.StartAt
	if pl.LastDoneAt != nil {
		base = *pl.LastDoneAt
	}
	t := base.AddDate(0, 0, pl.EveryDays)
	return &t
}

func (pl Plan) data() PlanData {
	return PlanData{ItemID: pl.ItemID, Title: pl.Title, EveryDays: pl.EveryDays, EveryUses: pl.EveryUses,
		AssigneeID: pl.AssigneeID, Active: pl.Active}
}
