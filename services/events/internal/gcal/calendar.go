// Package gcal pushes public events to a Google Calendar.
//
// A Kafka-driven worker consumes events.event.v1 and reconciles the calendar with the
// current event state (idempotent): public events are created or updated, events deleted
// or made private are removed. The event ID ↔ Google ID mapping is stored.
package gcal

import (
	"context"
	"encoding/hex"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/services/events/internal/event"
)

// Event is the Google view of a public event.
type Event struct {
	SourceID    string
	Summary     string
	Description string
	Location    string
	Start       time.Time
	End         time.Time
	AllDay      bool
	TimeZone    string
	// Recurrence holds RFC 5545 RRULE and EXDATE lines.
	Recurrence []string
}

// Calendar is the remote calendar.
type Calendar interface {
	// Put creates or replaces the event with the given Google ID.
	Put(ctx context.Context, googleID string, e Event) error
	// Delete removes the event; a missing event is not an error.
	Delete(ctx context.Context, googleID string) error
}

// GoogleID derives a deterministic Google event ID (base32hex alphabet) from an event ID,
// which makes creations idempotent.
func GoogleID(eventID string) string { return hex.EncodeToString([]byte(strings.ToLower(eventID))) }

// FromEvent maps an event to its Google representation.
func FromEvent(e event.Event) Event {
	loc := e.TZ()
	out := Event{
		SourceID: e.ID, Summary: e.Title, Description: e.Description, Location: e.Location,
		Start: e.StartsAt.In(loc), End: e.EndsAt.In(loc), AllDay: e.AllDay, TimeZone: e.Timezone,
	}
	if !e.Recurring() {
		return out
	}
	out.Recurrence = []string{"RRULE:" + e.Recurrence.RRule}
	if len(e.Recurrence.ExDates) == 0 {
		return out
	}
	vals := make([]string, len(e.Recurrence.ExDates))
	prefix := "EXDATE;TZID=" + e.Timezone + ":"
	for i, d := range e.Recurrence.ExDates {
		switch {
		case e.AllDay:
			prefix, vals[i] = "EXDATE;VALUE=DATE:", d.In(loc).Format("20060102")
		case e.Timezone == "UTC":
			prefix, vals[i] = "EXDATE:", d.UTC().Format("20060102T150405Z")
		default:
			vals[i] = d.In(loc).Format("20060102T150405")
		}
	}
	out.Recurrence = append(out.Recurrence, prefix+strings.Join(vals, ","))
	return out
}
