// Package event implements the event aggregate (calendar entries and machine bookings):
// commands are event-sourced through pkg/eventstore, queries expand occurrences.
package event

import (
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/services/events/internal/recurrence"
)

// Visibilities.
const (
	Public  = "public"
	Private = "private"
)

// Recurrence is an RFC 5545 rule with excluded occurrence starts.
type Recurrence struct {
	RRule   string      `bson:"rrule" json:"rrule"`
	ExDates []time.Time `bson:"exdates" json:"exdates"`
}

// Details are the user-editable fields of an event.
type Details struct {
	Title                 string      `bson:"title" json:"title"`
	Description           string      `bson:"description" json:"description"`
	StartsAt              time.Time   `bson:"starts_at" json:"starts_at"`
	EndsAt                time.Time   `bson:"ends_at" json:"ends_at"`
	AllDay                bool        `bson:"all_day" json:"all_day"`
	Timezone              string      `bson:"timezone" json:"timezone"`
	SiteID                string      `bson:"site_id" json:"site_id"`
	Location              string      `bson:"location" json:"location"`
	ItemIDs               []string    `bson:"item_ids" json:"item_ids"`
	ProjectID             string      `bson:"project_id,omitempty" json:"project_id,omitempty"`
	Visibility            string      `bson:"visibility" json:"visibility"`
	ExternalGuestsAllowed bool        `bson:"external_guests_allowed" json:"external_guests_allowed"`
	Recurrence            *Recurrence `bson:"recurrence,omitempty" json:"recurrence,omitempty"`
	// Invitees may see the details of a private event.
	Invitees Invitees `bson:"invitees" json:"invitees"`
	// InviteReadPrivateHolders also invites everyone holding events.event.read_private on the
	// event scope. Nil (events created before invitations) means true.
	InviteReadPrivateHolders *bool `bson:"invite_read_private_holders,omitempty" json:"invite_read_private_holders"`
	// ShowAsBusy shows the slot of a private event as reserved to people who cannot see it.
	ShowAsBusy bool `bson:"show_as_busy" json:"show_as_busy"`
}

// Invitees lists who is invited to a private event.
type Invitees struct {
	// UserIDs are Keycloak user IDs.
	UserIDs []string `bson:"user_ids" json:"user_ids"`
	// RoleIDs are global authz role IDs.
	RoleIDs []string `bson:"role_ids" json:"role_ids"`
	// ProjectRoleIDs are project authz role IDs.
	ProjectRoleIDs []string `bson:"project_role_ids" json:"project_role_ids"`
}

// InvitesReadPrivate reports whether read_private holders are invited (true when unset).
func (d Details) InvitesReadPrivate() bool {
	return d.InviteReadPrivateHolders == nil || *d.InviteReadPrivateHolders
}

// Event is the current state of an event aggregate.
type Event struct {
	ID      string `bson:"_id" json:"id"`
	Version int64  `bson:"version" json:"version"`
	Details `bson:",inline"`
	// CreatedBy is the Keycloak ID of the creator (the owner for API keys).
	CreatedBy string     `bson:"created_by" json:"created_by"`
	CreatedAt time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time  `bson:"updated_at" json:"updated_at"`
	DeletedAt *time.Time `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
	PurgeAt   *time.Time `bson:"purge_at,omitempty" json:"-"`
	// FirstStart and LastEnd bound every occurrence; LastEnd is nil for infinite series.
	FirstStart time.Time  `bson:"first_start" json:"-"`
	LastEnd    *time.Time `bson:"last_end" json:"-"`
	// Busy marks a redacted view of a private event the reader may only see as reserved.
	Busy bool `bson:"-" json:"busy"`
}

// TZ returns the event time zone (UTC when unknown).
func (e Event) TZ() *time.Location {
	loc, err := time.LoadLocation(e.Timezone)
	if err != nil {
		return time.UTC
	}
	return loc
}

// Series returns the schedule of the event.
func (e Event) Series() recurrence.Series {
	s := recurrence.Series{Start: e.StartsAt, End: e.EndsAt, AllDay: e.AllDay, Location: e.TZ()}
	if e.Recurrence != nil {
		s.RRule, s.ExDates = e.Recurrence.RRule, e.Recurrence.ExDates
	}
	return s
}

// Recurring reports whether the event repeats.
func (e Event) Recurring() bool { return e.Recurrence != nil && e.Recurrence.RRule != "" }

// View returns e with times expressed in the event time zone, for API output.
func (e Event) View() Event {
	loc := e.TZ()
	e.StartsAt, e.EndsAt = e.StartsAt.In(loc), e.EndsAt.In(loc)
	if e.Recurrence != nil {
		r := *e.Recurrence
		r.ExDates = make([]time.Time, len(e.Recurrence.ExDates))
		for i, d := range e.Recurrence.ExDates {
			r.ExDates[i] = d.In(loc)
		}
		e.Recurrence = &r
	}
	e.ItemIDs = orEmpty(e.ItemIDs)
	e.Invitees = Invitees{UserIDs: orEmpty(e.Invitees.UserIDs), RoleIDs: orEmpty(e.Invitees.RoleIDs),
		ProjectRoleIDs: orEmpty(e.Invitees.ProjectRoleIDs)}
	invite := e.InvitesReadPrivate()
	e.InviteReadPrivateHolders = &invite
	return e
}

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// ARN returns the resource identifier of an event.
func ARN(site, id string) arn.ARN { return arn.New("events", site, "event", id) }

// ARN returns the resource identifier of the event.
func (e Event) ARN() arn.ARN { return ARN(e.SiteID, e.ID) }

// Parents returns the site and project ARNs passed to authorization checks.
func (d Details) Parents() []arn.ARN {
	out := []arn.ARN{arn.New("settings", d.SiteID, "site", d.SiteID)}
	if d.ProjectID != "" {
		out = append(out, arn.New("projects", d.SiteID, "project", d.ProjectID))
	}
	return out
}
