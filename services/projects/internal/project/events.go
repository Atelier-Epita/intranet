package project

import "time"

// Event types published on projects.project.v1.
const (
	EventCreated       = "projects.project.created"
	EventUpdated       = "projects.project.updated"
	EventStatusChanged = "projects.project.status_changed"
	EventMemberAdded   = "projects.project.member_added"
	EventMemberRemoved = "projects.project.member_removed"
	EventDeleted       = "projects.project.deleted"
	// Topic carries the project aggregate events.
	Topic = "projects.project.v1"
)

// CreatedData is the payload of projects.project.created (no personal data).
type CreatedData struct {
	ProjectID  string   `bson:"project_id" json:"project_id"`
	SiteID     string   `bson:"site_id" json:"site_id"`
	Name       string   `bson:"name" json:"name"`
	OwnerID    string   `bson:"owner_id" json:"owner_id"`
	Status     string   `bson:"status" json:"status"`
	CustomerID string   `bson:"customer_id,omitempty" json:"customer_id,omitempty"`
	OrderID    string   `bson:"order_id,omitempty" json:"order_id,omitempty"`
	Tags       []string `bson:"tags" json:"tags"`
}

// UpdatedData is the payload of projects.project.updated; Fields lists the changed fields.
type UpdatedData struct {
	ProjectID  string   `bson:"project_id" json:"project_id"`
	Fields     []string `bson:"fields" json:"fields"`
	Name       string   `bson:"name" json:"name"`
	CustomerID string   `bson:"customer_id,omitempty" json:"customer_id,omitempty"`
	Tags       []string `bson:"tags" json:"tags"`
	Roles      *Roles   `bson:"roles,omitempty" json:"roles,omitempty"`
}

// StatusChangedData is the payload of projects.project.status_changed.
type StatusChangedData struct {
	ProjectID string `bson:"project_id" json:"project_id"`
	From      string `bson:"from" json:"from"`
	To        string `bson:"to" json:"to"`
}

// MemberData is the payload of projects.project.member_added / member_removed.
type MemberData struct {
	ProjectID string `bson:"project_id" json:"project_id"`
	SiteID    string `bson:"site_id" json:"site_id"`
	UserID    string `bson:"user_id" json:"user_id"`
}

// DeletedData is the payload of projects.project.deleted.
type DeletedData struct {
	ProjectID string    `bson:"project_id" json:"project_id"`
	SiteID    string    `bson:"site_id" json:"site_id"`
	PurgeAt   time.Time `bson:"purge_at" json:"purge_at"`
}
