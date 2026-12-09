// Package production implements the production items of the orders: one item per unit sold
// (with a short scannable code), the tasks generated from the product templates, parent/child
// groups (one barcode for a whole batch) and the append-only history of every change.
package production

import (
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// Resource types (ARN segments, event and audit names).
const (
	ItemType = "item"
	TaskType = "task"
)

// Item kinds.
const (
	KindUnit  = "unit"
	KindGroup = "group"
)

// Item statuses. The status of an item with tasks is derived from them.
const (
	ItemTodo       = "todo"
	ItemInProgress = "in_progress"
	ItemDone       = "done"
	ItemFailed     = "failed"
	ItemCancelled  = "cancelled"
)

// Task statuses.
const (
	TaskTodo       = "todo"
	TaskInProgress = "in_progress"
	TaskDone       = "done"
	TaskFailed     = "failed"
	TaskSkipped    = "skipped"
)

// TaskStatuses lists the task statuses.
var TaskStatuses = []string{TaskTodo, TaskInProgress, TaskDone, TaskFailed, TaskSkipped}

// Limits.
const (
	MaxUnitsPerLine  = 1000
	MaxItemsPerOrder = 5000
	MaxGroupSize     = 200
	MaxName          = 200
	MaxText          = 2000
	MaxTaskAssets    = 50
)

// Item is one produced unit of an order line, or a group (batch) of units.
type Item struct {
	ID         string            `bson:"_id" json:"id"`
	Version    int64             `bson:"version" json:"version"`
	OrderID    string            `bson:"order_id" json:"order_id"`
	SiteID     string            `bson:"site_id" json:"site_id"`
	ProjectID  string            `bson:"project_id" json:"project_id"`
	LineID     string            `bson:"line_id,omitempty" json:"line_id,omitempty"`
	ProductID  string            `bson:"product_id,omitempty" json:"product_id,omitempty"`
	SKU        string            `bson:"sku,omitempty" json:"sku,omitempty"`
	Kind       string            `bson:"kind" json:"kind"`
	Name       string            `bson:"name" json:"name"`
	Code       string            `bson:"code" json:"code"`
	ParentID   string            `bson:"parent_id,omitempty" json:"parent_id,omitempty"`
	Index      int               `bson:"index,omitempty" json:"index,omitempty"`
	Count      int               `bson:"count,omitempty" json:"count,omitempty"`
	Attributes map[string]string `bson:"attributes" json:"attributes"`
	Notes      string            `bson:"notes,omitempty" json:"notes,omitempty"`
	Status     string            `bson:"status" json:"status"`
	ReplacesID string            `bson:"replaces_id,omitempty" json:"replaces_id,omitempty"`
	// FailureReason is why the unit failed (status failed); its replacement points back through ReplacesID.
	FailureReason string `bson:"failure_reason,omitempty" json:"failure_reason,omitempty"`
	// AssetIDs are the designs attached to the item (see Design).
	AssetIDs  []string  `bson:"asset_ids,omitempty" json:"asset_ids,omitempty"`
	CreatedBy string    `bson:"created_by" json:"created_by"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`
}

// Task is a production step of an item, or of the whole order when ItemID is empty.
type Task struct {
	ID         string     `bson:"_id" json:"id"`
	Version    int64      `bson:"version" json:"version"`
	OrderID    string     `bson:"order_id" json:"order_id"`
	SiteID     string     `bson:"site_id" json:"site_id"`
	ProjectID  string     `bson:"project_id" json:"project_id"`
	ItemID     string     `bson:"item_id,omitempty" json:"item_id,omitempty"`
	LineID     string     `bson:"line_id,omitempty" json:"line_id,omitempty"`
	ProductID  string     `bson:"product_id,omitempty" json:"product_id,omitempty"`
	Name       string     `bson:"name" json:"name"`
	Mode       string     `bson:"mode" json:"mode"`
	Position   int        `bson:"position" json:"position"`
	Status     string     `bson:"status" json:"status"`
	AssigneeID string     `bson:"assignee_id,omitempty" json:"assignee_id,omitempty"`
	AssetIDs   []string   `bson:"asset_ids" json:"asset_ids"`
	Text       string     `bson:"text,omitempty" json:"text,omitempty"`
	StartedAt  *time.Time `bson:"started_at,omitempty" json:"started_at,omitempty"`
	DoneAt     *time.Time `bson:"done_at,omitempty" json:"done_at,omitempty"`
	CreatedAt  time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt  time.Time  `bson:"updated_at" json:"updated_at"`
}

// Event is one entry of the append-only history: who did what, when. ItemID is empty for
// order-level tasks and TaskID for item events.
type Event struct {
	ID      string            `bson:"_id" json:"id"`
	OrderID string            `bson:"order_id" json:"order_id"`
	ItemID  string            `bson:"item_id,omitempty" json:"item_id,omitempty"`
	TaskID  string            `bson:"task_id,omitempty" json:"task_id,omitempty"`
	Actor   string            `bson:"actor" json:"actor"`
	Action  string            `bson:"action" json:"action"`
	Detail  map[string]string `bson:"detail,omitempty" json:"detail,omitempty"`
	At      time.Time         `bson:"at" json:"at"`
}

// Event actions.
const (
	ActCreated    = "created"
	ActGrouped    = "grouped"
	ActUngrouped  = "ungrouped"
	ActStatus     = "status"
	ActTaskStatus = "task_status"
	ActTaskUpdate = "task_update"
	ActTaskAdded  = "task_added"
	ActCancelled  = "cancelled"
	ActNotes      = "notes"
	ActFailed     = "failed"
	ActDesign     = "design"
)

// ItemARN returns the identifier of an item.
func ItemARN(site, id string) arn.ARN { return arn.New(store.Service, site, ItemType, id) }

// Collection is the pattern covering the items of a site ("*" for all sites).
func Collection(site string) arn.ARN { return arn.New(store.Service, site, ItemType, arn.Wildcard) }

// ARN returns the identifier of i.
func (i Item) ARN() arn.ARN { return ItemARN(i.SiteID, i.ID) }

// Parents returns the authz parents of i: its site and its project.
func (i Item) Parents() []arn.ARN { return Parents(i.SiteID, i.ProjectID) }

// Parents returns the authz parents of the items of a project.
func Parents(site, project string) []arn.ARN {
	out := []arn.ARN{arn.New("settings", site, "site", site)}
	if project != "" {
		out = append(out, arn.New("projects", site, "project", project))
	}
	return out
}

// ARN returns the identifier of the task: tasks are authorised through their item's resource
// type, order-level tasks included.
func (t Task) ARN() arn.ARN { return ItemARN(t.SiteID, t.ID) }

// Parents returns the authz parents of t.
func (t Task) Parents() []arn.ARN { return Parents(t.SiteID, t.ProjectID) }

// Live reports whether the item still has to be produced.
func (i Item) Live() bool { return i.Status != ItemCancelled && i.Status != ItemFailed }

// Terminal reports whether the status ends the task.
func Terminal(status string) bool { return status == TaskDone || status == TaskSkipped }

// Derive returns the status of an item from its tasks: done when every task is done or skipped,
// in progress as soon as one started, todo otherwise.
func Derive(current string, tasks []Task) string {
	if current == ItemCancelled || current == ItemFailed || len(tasks) == 0 {
		return current
	}
	all, any := true, false
	for _, t := range tasks {
		if !Terminal(t.Status) {
			all = false
		}
		if t.Status != TaskTodo {
			any = true
		}
	}
	switch {
	case all:
		return ItemDone
	case any:
		return ItemInProgress
	}
	return ItemTodo
}

// Progress summarises the production of an order.
type Progress struct {
	Items      int            `json:"items"`
	Done       int            `json:"done"`
	Percent    int            `json:"percent"`
	TasksTotal int            `json:"tasks_total"`
	Tasks      map[string]int `json:"tasks"`
}

// Summarize computes the progress of items (groups excluded) and their tasks.
func Summarize(items []Item, tasks []Task) Progress {
	p := Progress{Tasks: map[string]int{}}
	for _, s := range TaskStatuses {
		p.Tasks[s] = 0
	}
	for _, i := range items {
		if i.Kind == KindGroup || !i.Live() {
			continue
		}
		p.Items++
		if i.Status == ItemDone {
			p.Done++
		}
	}
	for _, t := range tasks {
		p.TasksTotal++
		p.Tasks[t.Status]++
	}
	if p.Items > 0 {
		p.Percent = p.Done * 100 / p.Items
	}
	return p
}
