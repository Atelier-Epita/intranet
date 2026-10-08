// Package issue implements item issues reported by members (status open → in_progress → resolved).
package issue

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
)

// Statuses (French slugs).
const (
	StatusOpen       = "open"
	StatusInProgress = "in_progress"
	StatusResolved   = "resolved"
)

// Statuses lists the issue statuses.
var Statuses = []string{StatusOpen, StatusInProgress, StatusResolved}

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

// ARN returns the resource identifier of an issue.
func ARN(site, id string) arn.ARN { return arn.New("inventory", site, "issue", id) }

// ARN returns the resource identifier of the issue.
func (is Issue) ARN() arn.ARN { return ARN(is.SiteID, is.ID) }

// Parents returns the authz parents of the issue.
func (is Issue) Parents() []arn.ARN { return item.Parents(is.SiteID, is.ProjectID) }

func (is Issue) data() Data {
	return Data{ItemID: is.ItemID, Title: is.Title, Status: is.Status, Photos: is.Photos, AssigneeID: is.AssigneeID,
		Resolution: is.Resolution}
}

func validPhotos(ps []string) bool {
	if len(ps) > 20 {
		return false
	}
	for _, p := range ps {
		if !ids.Valid(p) {
			return false
		}
	}
	return true
}

func validate(title, desc string, photos []string, assignee string) error {
	f := map[string]string{}
	if t := strings.TrimSpace(title); t == "" || len([]rune(t)) > 200 {
		f["title"] = "required"
	}
	if len([]rune(desc)) > 4000 {
		f["description"] = "max"
	}
	if !validPhotos(photos) {
		f["photos"] = "file_id"
	}
	if len(assignee) > 64 {
		f["assignee_id"] = "max"
	}
	if len(f) > 0 {
		return problem.Validation(f)
	}
	return nil
}

var (
	errNotFound   = problem.NotFound("issue_not_found", "issue not found")
	errConcurrent = problem.Conflict("concurrent_modification", "issue was modified concurrently, retry")
)

func unavailable(err error) error { return problem.Unavailable("issue store unavailable").Wrap(err) }

func validStatus(s string) bool { return slices.Contains(Statuses, s) }

func save(ctx context.Context, st *store.Store, is *Issue, expected int64, action string, changes ...eventstore.Change) error {
	rec := store.Record(ctx, "inventory.issue."+action, is.ARN().String()).
		WithRef("item", item.ARN(is.SiteID, is.ItemID).String())
	v, err := st.Events.Save(ctx, eventstore.Commit{
		AggregateType: "issue", AggregateID: is.ID, Site: is.SiteID, ExpectedVersion: expected, Changes: changes,
		State: is, StateColl: st.Issues, Audit: []audit.Record{rec},
	})
	if errors.Is(err, eventstore.ErrConcurrency) {
		return errConcurrent
	}
	if err != nil {
		return unavailable(err)
	}
	is.Version = v
	return nil
}
