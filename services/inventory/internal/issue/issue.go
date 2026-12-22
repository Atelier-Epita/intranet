// Package issue implements item issues reported by members (status open → in_progress → resolved).
package issue

import (
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/valid"
)

// Statuses.
const (
	StatusOpen       = "open"
	StatusInProgress = "in_progress"
	StatusResolved   = "resolved"
)

// Event types published on inventory.issue.v1.
const (
	EventReported      = "inventory.issue.reported"
	EventUpdated       = "inventory.issue.updated"
	EventStatusChanged = "inventory.issue.status_changed"
)

// Issue is the current-state document of an issue.
type Issue struct {
	ID          string     `bson:"_id" json:"id"`
	Version     int64      `bson:"version" json:"version"`
	ItemID      string     `bson:"item_id" json:"item_id"`
	SiteID      string     `bson:"site_id" json:"site_id"`
	ProjectID   string     `bson:"project_id,omitempty" json:"project_id,omitempty"`
	Title       string     `bson:"title" json:"title"`
	Description string     `bson:"description,omitempty" json:"description,omitempty"`
	Photos      []string   `bson:"photos" json:"photos"`
	Status      string     `bson:"status" json:"status"`
	ReportedBy  string     `bson:"reported_by" json:"reported_by"`
	AssigneeID  string     `bson:"assignee_id,omitempty" json:"assignee_id,omitempty"`
	Resolution  string     `bson:"resolution,omitempty" json:"resolution,omitempty"`
	CreatedAt   time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time  `bson:"updated_at" json:"updated_at"`
	ResolvedAt  *time.Time `bson:"resolved_at,omitempty" json:"resolved_at,omitempty"`
}

// Input describes an issue to report.
type Input struct {
	ItemID      string   `json:"item_id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Photos      []string `json:"photos"`
}

// Patch updates the description of an issue; nil fields are unchanged.
type Patch struct {
	Title       *string   `json:"title"`
	Description *string   `json:"description"`
	Photos      *[]string `json:"photos"`
	AssigneeID  *string   `json:"assignee_id"`
}

// Data is the payload of every issue event.
type Data struct {
	ItemID     string   `bson:"item_id" json:"item_id"`
	Title      string   `bson:"title" json:"title"`
	Status     string   `bson:"status" json:"status"`
	From       string   `bson:"from,omitempty" json:"from,omitempty"`
	Photos     []string `bson:"photos" json:"photos"`
	AssigneeID string   `bson:"assignee_id,omitempty" json:"assignee_id,omitempty"`
	Resolution string   `bson:"resolution,omitempty" json:"resolution,omitempty"`
}

// ARN returns the resource identifier of the issue.
func (is Issue) ARN() arn.ARN { return arn.New("inventory", is.SiteID, "issue", is.ID) }

// Parents returns the authz parents of the issue.
func (is Issue) Parents() []arn.ARN { return item.Parents(is.SiteID, is.ProjectID) }

func (is Issue) data() Data {
	return Data{ItemID: is.ItemID, Title: is.Title, Status: is.Status, Photos: is.Photos, AssigneeID: is.AssigneeID,
		Resolution: is.Resolution}
}

func validate(title, desc string, photos []string, assignee string) error {
	f := valid.Fields{}
	f.Check(valid.Title(title), "title", "required")
	f.Check(valid.Max(desc, 4000), "description", "max")
	f.Check(valid.FileIDs(photos), "photos", "file_id")
	f.Check(len(assignee) <= 64, "assignee_id", "max")
	return f.Err()
}

var (
	errNotFound   = problem.NotFound("issue_not_found", "issue not found")
	errConcurrent = problem.Conflict("concurrent_modification", "issue was modified concurrently, retry")
)

// unavailable converts a store error (nil stays nil).
func unavailable(err error) error {
	if err == nil {
		return nil
	}
	return problem.Unavailable("issue store unavailable").Wrap(err)
}
