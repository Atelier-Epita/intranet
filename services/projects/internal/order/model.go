// Package order tracks the production of a textile order, which is a project: articles and their
// marking operations, one item per garment and one task per item and operation.
package order

import (
	"slices"
	"time"
)

// Sub-resource types (ARN segments and audit actions).
const (
	TypeArticle = "order_article"
	TypeItem    = "order_item"
	TypeTask    = "order_task"
)

// Task statuses.
const (
	TaskTodo    = "todo"
	TaskClaimed = "claimed"
	TaskDone    = "done"
	TaskFailed  = "failed"
)

// Item statuses, derived from the tasks and the handover.
const (
	ItemNotStarted = "not_started"
	ItemStarted    = "started"
	ItemPartial    = "partial"
	ItemFinished   = "finished"
	ItemFailed     = "failed"
	ItemGiven      = "given"
)

// Operation zones and techniques.
var (
	Zones      = []string{"back", "heart", "front", "sleeve", "other"}
	Techniques = []string{"embroidery", "flex", "print", "other"}
)

// Limits.
const (
	MaxArticles   = 20
	MaxOperations = 10
	MaxSizes      = 20
	MaxBatch      = 500
	MaxQuantity   = 100
	MaxLabel      = 120
	MaxText       = 200
	MaxNotes      = 2000
	MaxMinutes    = 600
	MaxMockups    = 6
)

// Operation is one marking applied to every garment of an article.
type Operation struct {
	ID        string `bson:"id" json:"id"`
	Label     string `bson:"label" json:"label"`
	Zone      string `bson:"zone" json:"zone"`
	Technique string `bson:"technique" json:"technique"`
	Minutes   int    `bson:"minutes" json:"minutes"`
	// FileID is the machine file (DST, SVG...) among the project files.
	FileID string `bson:"file_id,omitempty" json:"file_id,omitempty"`
	Notes  string `bson:"notes,omitempty" json:"notes,omitempty"`
	// Personalised operations take a text per item and are skipped when it is empty.
	Personalised bool `bson:"personalised" json:"personalised"`
}

// Article is a garment model of an order.
type Article struct {
	ID            string      `bson:"_id" json:"id"`
	ProjectID     string      `bson:"project_id" json:"project_id"`
	Label         string      `bson:"label" json:"label"`
	Color         string      `bson:"color,omitempty" json:"color,omitempty"`
	Sizes         []string    `bson:"sizes" json:"sizes"`
	Operations    []Operation `bson:"operations" json:"operations"`
	MockupFileIDs []string    `bson:"mockup_file_ids" json:"mockup_file_ids"`
	SheetFileID   string      `bson:"sheet_file_id,omitempty" json:"sheet_file_id,omitempty"`
	CreatedAt     time.Time   `bson:"created_at" json:"created_at"`
	UpdatedAt     time.Time   `bson:"updated_at" json:"updated_at"`
}

// Operation returns the operation of a with the given ID.
func (a Article) Operation(id string) (Operation, bool) {
	i := slices.IndexFunc(a.Operations, func(o Operation) bool { return o.ID == id })
	if i < 0 {
		return Operation{}, false
	}
	return a.Operations[i], true
}

// Item is one garment for one recipient.
type Item struct {
	ID        string `bson:"_id" json:"id"`
	ProjectID string `bson:"project_id" json:"project_id"`
	ArticleID string `bson:"article_id" json:"article_id"`
	Recipient string `bson:"recipient" json:"recipient"`
	Size      string `bson:"size" json:"size"`
	// Texts holds the personal texts, by operation ID.
	Texts   map[string]string `bson:"texts" json:"texts"`
	Status  string            `bson:"status" json:"status"`
	GivenAt *time.Time        `bson:"given_at,omitempty" json:"given_at,omitempty"`
	// ReservedBy is the member working on the garment: one garment per member at a time.
	ReservedBy string     `bson:"reserved_by,omitempty" json:"reserved_by,omitempty"`
	ReservedAt *time.Time `bson:"reserved_at,omitempty" json:"reserved_at,omitempty"`
	// StepAt is when the work on the next marking started, to measure the time spent.
	StepAt *time.Time `bson:"step_at,omitempty" json:"step_at,omitempty"`
	// Source is SourceLink for garments sent by the client, empty otherwise.
	Source      string    `bson:"source,omitempty" json:"source,omitempty"`
	SearchTerms []string  `bson:"search_terms" json:"-"`
	CreatedAt   time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time `bson:"updated_at" json:"updated_at"`
}

// Task is one operation to run on one item. Recipient, size and text are copied from the item so
// a task list is readable on its own.
type Task struct {
	ID          string `bson:"_id" json:"id"`
	ProjectID   string `bson:"project_id" json:"project_id"`
	ArticleID   string `bson:"article_id" json:"article_id"`
	OperationID string `bson:"operation_id" json:"operation_id"`
	ItemID      string `bson:"item_id" json:"item_id"`
	Recipient   string `bson:"recipient" json:"recipient"`
	Size        string `bson:"size" json:"size"`
	Text        string `bson:"text,omitempty" json:"text,omitempty"`
	// FileID is the machine file made for this text, among the project files.
	FileID     string     `bson:"file_id,omitempty" json:"file_id,omitempty"`
	Minutes    int        `bson:"minutes" json:"minutes"`
	Status     string     `bson:"status" json:"status"`
	AssigneeID string     `bson:"assignee_id,omitempty" json:"assignee_id,omitempty"`
	Reason     string     `bson:"reason,omitempty" json:"reason,omitempty"`
	ClaimedAt  *time.Time `bson:"claimed_at,omitempty" json:"claimed_at,omitempty"`
	DoneAt     *time.Time `bson:"done_at,omitempty" json:"done_at,omitempty"`
	UpdatedAt  time.Time  `bson:"updated_at" json:"updated_at"`
}

// itemStatus derives the status of an item from its tasks.
func itemStatus(given bool, tasks []Task) string {
	if given {
		return ItemGiven
	}
	n := map[string]int{}
	for _, t := range tasks {
		n[t.Status]++
	}
	switch {
	case n[TaskFailed] > 0:
		return ItemFailed
	case len(tasks) > 0 && n[TaskDone] == len(tasks):
		return ItemFinished
	case n[TaskDone] > 0:
		return ItemPartial
	case n[TaskClaimed] > 0:
		return ItemStarted
	}
	return ItemNotStarted
}
