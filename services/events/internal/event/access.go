package event

import (
	"slices"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// BusyTitle replaces the title of private events shown as reserved.
const BusyTitle = "Réservé"

// Level is how much of an event a reader sees.
type Level int

// Visibility levels.
const (
	// Hidden events are not shown at all.
	Hidden Level = iota
	// Busy events only show their slot, place and items (see Event.Redacted).
	Busy
	// Full events show every detail.
	Full
)

// Scope is a set of events granted by a permission (see authzclient.Scope).
type Scope struct {
	All      bool
	Sites    []string
	Projects []string
	IDs      []string
}

// covers reports whether e is in s.
func (s Scope) covers(e Event) bool {
	return s.All || slices.Contains(s.Sites, e.SiteID) || (e.ProjectID != "" && slices.Contains(s.Projects, e.ProjectID)) ||
		slices.Contains(s.IDs, e.ID)
}

// conds returns the query conditions matching s, ignoring All (nil when s is empty).
func (s Scope) conds() bson.A {
	var or bson.A
	in := func(field string, v []string) {
		if len(v) > 0 {
			or = append(or, bson.D{{Key: field, Value: bson.D{{Key: "$in", Value: v}}}})
		}
	}
	in("site_id", s.Sites)
	in("project_id", s.Projects)
	in("_id", s.IDs)
	return or
}

// Access describes a reader. The zero value is an anonymous reader: public events, and private
// events shown as busy.
type Access struct {
	UserID string
	// RoleIDs and ProjectRoleIDs are the reader's authz roles.
	RoleIDs        []string
	ProjectRoleIDs []string
	// Manage sees every event (events.event.update, or manage_all in admin mode).
	Manage Scope
	// ReadPrivate sees the private events inviting read_private holders.
	ReadPrivate Scope
}

// Level returns what the reader sees of e. This is the single visibility rule; filter mirrors it.
func (a Access) Level(e Event) Level {
	if e.Visibility == Public || a.invited(e) {
		return Full
	}
	if e.ShowAsBusy {
		return Busy
	}
	return Hidden
}

// invited reports whether the reader sees the details of a private event.
func (a Access) invited(e Event) bool {
	uid := a.UserID != "" && (e.CreatedBy == a.UserID || slices.Contains(e.Invitees.UserIDs, a.UserID))
	return uid || a.Manage.covers(e) || invited(e.Invitees.RoleIDs, a.RoleIDs) ||
		invited(e.Invitees.ProjectRoleIDs, a.ProjectRoleIDs) || (e.InvitesReadPrivate() && a.ReadPrivate.covers(e))
}

// View returns e as the reader sees it (API times, redacted when busy); ok is false when hidden.
func (a Access) View(e Event) (Event, bool) {
	switch a.Level(e) {
	case Full:
		return e.View(), true
	case Busy:
		return e.Redacted().View(), true
	}
	return Event{}, false
}

// filter returns the query condition selecting the events of Level Busy or Full (nil for all).
func (a Access) filter() bson.D {
	if a.Manage.All {
		return nil
	}
	or := bson.A{bson.D{{Key: "visibility", Value: Public}}, bson.D{{Key: "show_as_busy", Value: true}}}
	eq := func(field string, v any) { or = append(or, bson.D{{Key: field, Value: v}}) }
	if a.UserID != "" {
		eq("created_by", a.UserID)
		eq("invitees.user_ids", a.UserID)
	}
	if len(a.RoleIDs) > 0 {
		eq("invitees.role_ids", bson.D{{Key: "$in", Value: a.RoleIDs}})
	}
	if len(a.ProjectRoleIDs) > 0 {
		eq("invitees.project_role_ids", bson.D{{Key: "$in", Value: a.ProjectRoleIDs}})
	}
	or = append(or, a.Manage.conds()...)
	// Unset means invited (events created before invitations).
	open := bson.D{{Key: "invite_read_private_holders", Value: bson.D{{Key: "$ne", Value: false}}}}
	if rp := a.ReadPrivate.conds(); a.ReadPrivate.All {
		or = append(or, open)
	} else if len(rp) > 0 {
		or = append(or, bson.D{{Key: "$and", Value: bson.A{open, bson.D{{Key: "$or", Value: rp}}}}})
	}
	return bson.D{{Key: "$or", Value: or}}
}

// Redacted returns the reserved view of e: its slot, place and items, without details or invitees.
func (e Event) Redacted() Event {
	return Event{
		ID: e.ID, Version: e.Version, CreatedAt: e.CreatedAt, UpdatedAt: e.UpdatedAt, FirstStart: e.FirstStart,
		LastEnd: e.LastEnd, Busy: true,
		Details: Details{
			Title: BusyTitle, StartsAt: e.StartsAt, EndsAt: e.EndsAt, AllDay: e.AllDay, Timezone: e.Timezone,
			SiteID: e.SiteID, Location: e.Location, ItemIDs: e.ItemIDs, Visibility: e.Visibility,
			Recurrence: e.Recurrence, ShowAsBusy: true, InviteReadPrivateHolders: new(bool),
		},
	}
}
