package ics

import (
	"io"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	utcFormat  = "20060102T150405Z"
	dateFormat = "20060102"
)

// Event is one VEVENT; a recurring event keeps its RRULE and EXDATEs.
type Event struct {
	UID         string
	Summary     string
	Description string
	Location    string
	URL         string
	Start       time.Time
	End         time.Time
	AllDay      bool
	TZ          *time.Location
	RRule       string
	ExDates     []time.Time
	Created     time.Time
	Modified    time.Time
	Sequence    int64
	// Class is the access classification (ClassPublic when empty).
	Class string
}

// Access classifications.
const (
	ClassPublic       = "PUBLIC"
	ClassPrivate      = "PRIVATE"
	ClassConfidential = "CONFIDENTIAL"
)

// Calendar is a published calendar.
type Calendar struct {
	Name string
	// TZ is the default time zone advertised with X-WR-TIMEZONE.
	TZ     *time.Location
	Events []Event
	// Now bounds the generated time zone definitions (defaults to the current time).
	Now time.Time
}

// ProdID identifies the generator.
const ProdID = "-//Atelier//Intranet Events//FR"

func isUTC(loc *time.Location) bool { return loc == nil || loc == time.UTC || loc.String() == "UTC" }

// Write renders c as an RFC 5545 VCALENDAR.
func Write(out io.Writer, c Calendar) error {
	w := newWriter(out)
	w.raw("BEGIN:VCALENDAR")
	w.prop("VERSION", "2.0")
	w.prop("PRODID", ProdID)
	w.prop("CALSCALE", "GREGORIAN")
	w.prop("METHOD", "PUBLISH")
	w.text("X-WR-CALNAME", c.Name)
	if c.TZ != nil {
		w.text("X-WR-TIMEZONE", c.TZ.String())
	}
	w.prop("REFRESH-INTERVAL", "PT1H", "VALUE=DURATION")
	w.prop("X-PUBLISHED-TTL", "PT1H")
	now := c.Now
	if now.IsZero() {
		now = time.Now()
	}
	for _, tz := range zones(c.Events) {
		writeTimezone(w, tz.loc, tz.from-1, now.Year()+2)
	}
	for _, e := range c.Events {
		writeEvent(w, e)
	}
	w.raw("END:VCALENDAR")
	return w.flush()
}

type zone struct {
	loc  *time.Location
	from int
}

// zones lists the non-UTC time zones used by timed events with their earliest year.
func zones(events []Event) []zone {
	var out []zone
	for _, e := range events {
		if e.AllDay || isUTC(e.TZ) {
			continue
		}
		y := e.Start.In(e.TZ).Year()
		i := slices.IndexFunc(out, func(z zone) bool { return z.loc.String() == e.TZ.String() })
		switch {
		case i < 0:
			out = append(out, zone{loc: e.TZ, from: y})
		case y < out[i].from:
			out[i].from = y
		}
	}
	slices.SortFunc(out, func(a, b zone) int { return strings.Compare(a.loc.String(), b.loc.String()) })
	return out
}

// timeProp writes a DATE, UTC DATE-TIME or zoned DATE-TIME property.
func timeProp(w *writer, name string, e Event, ts ...time.Time) {
	vals := make([]string, len(ts))
	switch {
	case e.AllDay:
		for i, t := range ts {
			vals[i] = t.In(tzOrUTC(e.TZ)).Format(dateFormat)
		}
		w.prop(name, strings.Join(vals, ","), "VALUE=DATE")
	case isUTC(e.TZ):
		for i, t := range ts {
			vals[i] = t.UTC().Format(utcFormat)
		}
		w.prop(name, strings.Join(vals, ","))
	default:
		for i, t := range ts {
			vals[i] = t.In(e.TZ).Format(localFormat)
		}
		w.prop(name, strings.Join(vals, ","), "TZID="+e.TZ.String())
	}
}

func tzOrUTC(loc *time.Location) *time.Location {
	if loc == nil {
		return time.UTC
	}
	return loc
}

func writeEvent(w *writer, e Event) {
	w.raw("BEGIN:VEVENT")
	w.prop("UID", e.UID)
	w.prop("DTSTAMP", e.Modified.UTC().Format(utcFormat))
	if !e.Created.IsZero() {
		w.prop("CREATED", e.Created.UTC().Format(utcFormat))
	}
	w.prop("LAST-MODIFIED", e.Modified.UTC().Format(utcFormat))
	w.prop("SEQUENCE", strconv.FormatInt(max(e.Sequence-1, 0), 10))
	timeProp(w, "DTSTART", e, e.Start)
	timeProp(w, "DTEND", e, e.End)
	if e.RRule != "" {
		w.prop("RRULE", e.RRule)
		if len(e.ExDates) > 0 {
			timeProp(w, "EXDATE", e, e.ExDates...)
		}
	}
	w.text("SUMMARY", e.Summary)
	w.text("DESCRIPTION", e.Description)
	w.text("LOCATION", e.Location)
	if e.URL != "" {
		w.prop("URL", e.URL, "VALUE=URI")
	}
	class := e.Class
	if class == "" {
		class = ClassPublic
	}
	w.prop("CLASS", class)
	w.prop("TRANSP", "OPAQUE")
	w.raw("END:VEVENT")
}
