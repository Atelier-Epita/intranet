// Package production follows the making of what a sale project has sold. Every unit of every order
// line is an item with a short scannable code; every option applied to a unit is an item too, with
// its own status. Items carry the tasks of their product, can be grouped under one code, and keep an
// append-only history. The project is the source of truth: sales only mirrors the summary published
// after each change.
package production

import (
	"maps"
	"slices"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

// ItemType is the resource type of items (ARN segment, event and audit names).
const ItemType = "item"

// Item kinds.
const (
	KindUnit   = "unit"
	KindGroup  = "group"
	KindOption = "option"
)

// Item statuses. The status of an item with tasks is derived from them.
const (
	ItemTodo       = "todo"
	ItemWaiting    = "waiting"
	ItemInProgress = "in_progress"
	ItemDone       = "done"
	ItemFailed     = "failed"
	ItemCancelled  = "cancelled"
)

// ItemStatuses lists the item statuses.
var ItemStatuses = []string{ItemTodo, ItemWaiting, ItemInProgress, ItemDone, ItemFailed, ItemCancelled}

// WaitingReasons lists why an item waits.
var WaitingReasons = []string{"delivery", "customer", "other"}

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

// Task modes: one task per item, or one for the whole order and product.
const (
	TaskPerUnit  = "per_unit"
	TaskPerOrder = "per_order"
)

// Limits.
const (
	MaxUnitsPerLine  = 1000
	MaxItemsPerOrder = 10000
)

// File is a file given for one line, owned by the order.
type File struct {
	ID          string `bson:"id" json:"id"`
	Name        string `bson:"name" json:"name"`
	ContentType string `bson:"content_type,omitempty" json:"content_type,omitempty"`
	SHA256      string `bson:"sha256,omitempty" json:"sha256,omitempty"`
}

// Personalization is one personalised field of a line: a text, files or images.
type Personalization struct {
	Key   string `bson:"key" json:"key"`
	Label string `bson:"label" json:"label"`
	Type  string `bson:"type" json:"type"`
	Text  string `bson:"text,omitempty" json:"text,omitempty"`
	Files []File `bson:"files,omitempty" json:"files,omitempty"`
}

func samePersonalization(a, b []Personalization) bool {
	return slices.EqualFunc(a, b, func(x, y Personalization) bool {
		return x.Key == y.Key && x.Label == y.Label && x.Type == y.Type && x.Text == y.Text && slices.Equal(x.Files, y.Files)
	})
}

// Item is one unit sold, one option of a unit, or a group (batch) of units.
type Item struct {
	ID        string `bson:"_id" json:"id"`
	Version   int64  `bson:"version" json:"version"`
	OrderID   string `bson:"order_id,omitempty" json:"order_id,omitempty"`
	SiteID    string `bson:"site_id" json:"site_id"`
	ProjectID string `bson:"project_id" json:"project_id"`
	LineID    string `bson:"line_id,omitempty" json:"line_id,omitempty"`
	ProductID string `bson:"product_id,omitempty" json:"product_id,omitempty"`
	SKU       string `bson:"sku,omitempty" json:"sku,omitempty"`
	Kind      string `bson:"kind" json:"kind"`
	Name      string `bson:"name" json:"name"`
	Code      string `bson:"code" json:"code"`
	// ParentID is the group of a unit.
	ParentID string `bson:"parent_id,omitempty" json:"parent_id,omitempty"`
	// HostID is the item an option is applied to, UnitID the unit at the top of these hosts.
	HostID string `bson:"host_id,omitempty" json:"host_id,omitempty"`
	UnitID string `bson:"unit_id,omitempty" json:"unit_id,omitempty"`
	// OptionName is the name of the option, also in Name (options only).
	OptionName string `bson:"option_name,omitempty" json:"option_name,omitempty"`
	// Slot is the place taken in the order: a line and a rank, within the host for an option. Failed
	// items that were replaced and cancelled ones have none.
	Slot string `bson:"slot,omitempty" json:"-"`
	// Surplus is set on the items kept because work was done on them although the order no longer asks
	// for them.
	Surplus bool `bson:"surplus,omitempty" json:"surplus,omitempty"`
	// Index is the rank among the Count units of the line, or among the same options of the host.
	Index           int               `bson:"index,omitempty" json:"index,omitempty"`
	Count           int               `bson:"count,omitempty" json:"count,omitempty"`
	Sourcing        string            `bson:"sourcing,omitempty" json:"sourcing,omitempty"`
	Attributes      map[string]string `bson:"attributes" json:"attributes"`
	Personalization []Personalization `bson:"personalization,omitempty" json:"personalization,omitempty"`
	Notes           string            `bson:"notes,omitempty" json:"notes,omitempty"`
	// Status is the own status of the item; Overall also counts its options.
	Status        string `bson:"status" json:"status"`
	Overall       string `bson:"overall" json:"overall"`
	WaitingReason string `bson:"waiting_reason,omitempty" json:"waiting_reason,omitempty"`
	WaitingNote   string `bson:"waiting_note,omitempty" json:"waiting_note,omitempty"`
	ReplacesID    string `bson:"replaces_id,omitempty" json:"replaces_id,omitempty"`
	// FailureReason is why the item failed; its replacement points back through ReplacesID.
	FailureReason string `bson:"failure_reason,omitempty" json:"failure_reason,omitempty"`
	// AssetIDs are the designs attached to the item (see Design).
	AssetIDs    []string  `bson:"asset_ids,omitempty" json:"asset_ids,omitempty"`
	SearchTerms []string  `bson:"search_terms" json:"-"`
	Importing   bool      `bson:"importing,omitempty" json:"-"`
	CreatedBy   string    `bson:"created_by" json:"created_by"`
	CreatedAt   time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time `bson:"updated_at" json:"updated_at"`
}

// Task is a production step of an item, or of the whole order when ItemID is empty.
type Task struct {
	ID         string   `bson:"_id" json:"id"`
	Version    int64    `bson:"version" json:"version"`
	OrderID    string   `bson:"order_id,omitempty" json:"order_id,omitempty"`
	SiteID     string   `bson:"site_id" json:"site_id"`
	ProjectID  string   `bson:"project_id" json:"project_id"`
	ItemID     string   `bson:"item_id,omitempty" json:"item_id,omitempty"`
	LineID     string   `bson:"line_id,omitempty" json:"line_id,omitempty"`
	ProductID  string   `bson:"product_id,omitempty" json:"product_id,omitempty"`
	Name       string   `bson:"name" json:"name"`
	Mode       string   `bson:"mode" json:"mode"`
	Position   int      `bson:"position" json:"position"`
	Status     string   `bson:"status" json:"status"`
	AssigneeID string   `bson:"assignee_id,omitempty" json:"assignee_id,omitempty"`
	AssetIDs   []string `bson:"asset_ids" json:"asset_ids"`
	Text       string   `bson:"text,omitempty" json:"text,omitempty"`
	// Closed is set when the item failed or was cancelled: nobody has to do the task any more.
	Closed    bool       `bson:"closed,omitempty" json:"-"`
	Importing bool       `bson:"importing,omitempty" json:"-"`
	StartedAt *time.Time `bson:"started_at,omitempty" json:"started_at,omitempty"`
	DoneAt    *time.Time `bson:"done_at,omitempty" json:"done_at,omitempty"`
	CreatedAt time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time  `bson:"updated_at" json:"updated_at"`
}

// Event is one entry of the append-only history: who did what, when. ItemID is empty for
// order-level tasks and TaskID for item events.
type Event struct {
	ID        string            `bson:"_id" json:"id"`
	ProjectID string            `bson:"project_id" json:"project_id"`
	OrderID   string            `bson:"order_id,omitempty" json:"order_id,omitempty"`
	ItemID    string            `bson:"item_id,omitempty" json:"item_id,omitempty"`
	TaskID    string            `bson:"task_id,omitempty" json:"task_id,omitempty"`
	Actor     string            `bson:"actor" json:"actor"`
	Action    string            `bson:"action" json:"action"`
	Detail    map[string]string `bson:"detail,omitempty" json:"detail,omitempty"`
	At        time.Time         `bson:"at" json:"at"`
}

// Event actions.
const (
	ActCreated    = "created"
	ActUpdated    = "updated"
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

// Parents returns the authz parents of the items of a project: its site and the project.
func Parents(site, project string) []arn.ARN {
	return []arn.ARN{arn.Site(site), arn.Project(site, project)}
}

// ARN returns the identifier of i.
func (i Item) ARN() arn.ARN { return ItemARN(i.SiteID, i.ID) }

// Parents returns the authz parents of i.
func (i Item) Parents() []arn.ARN { return Parents(i.SiteID, i.ProjectID) }

// Project returns the ID of the project of i.
func (i Item) Project() string { return i.ProjectID }

// ARN returns the identifier of the task: tasks are authorised through the resource type of the
// items, order-level tasks included.
func (t Task) ARN() arn.ARN { return ItemARN(t.SiteID, t.ID) }

// Parents returns the authz parents of t.
func (t Task) Parents() []arn.ARN { return Parents(t.SiteID, t.ProjectID) }

// Project returns the ID of the project of t.
func (t Task) Project() string { return t.ProjectID }

// Live reports whether the item still counts: neither failed nor cancelled.
func (i Item) Live() bool { return live(i.Status) }

func live(status string) bool { return status != ItemCancelled && status != ItemFailed }

// values returns the attribute values of i, sorted by key.
func (i Item) values() []string {
	out := make([]string, 0, len(i.Attributes))
	for _, k := range slices.Sorted(maps.Keys(i.Attributes)) {
		out = append(out, i.Attributes[k])
	}
	return out
}

// Combine returns the status of a set from the ones of its live members: done when all are, waiting
// when the only thing left to do waits, in progress once something started, todo otherwise.
func Combine(statuses []string) string {
	n := map[string]int{}
	for _, s := range statuses {
		n[s]++
	}
	done := n[ItemDone] + n[TaskSkipped]
	switch {
	case done == len(statuses):
		return ItemDone
	case n[ItemInProgress] > 0:
		return ItemInProgress
	case n[ItemWaiting] > 0 && (done == 0 || n[ItemTodo] == 0):
		return ItemWaiting
	case done > 0 || n[TaskFailed] > 0:
		return ItemInProgress
	}
	return ItemTodo
}

// Derive returns the status of an item from its tasks. An item without tasks, failed or cancelled
// keeps its own; a waiting one waits until its tasks are finished or work starts again.
func Derive(current string, tasks []Task) string {
	if !live(current) || len(tasks) == 0 {
		return current
	}
	statuses := make([]string, len(tasks))
	for i, t := range tasks {
		statuses[i] = t.Status
	}
	next := Combine(statuses)
	if current == ItemWaiting && next != ItemDone {
		return ItemWaiting
	}
	return next
}
