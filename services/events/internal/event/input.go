package event

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/events/internal/recurrence"
)

// Limits on event fields.
const (
	MaxTitle       = 200
	MaxDescription = 10000
	MaxLocation    = 200
	MaxItems       = 50
	MaxExDates     = 500
	// MaxDuration bounds one occurrence.
	MaxDuration = 92 * 24 * time.Hour
)

var slugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

// Patch is a partial update; nil fields are left unchanged. An empty recurrence rule
// turns a recurring event into a single one.
type Patch struct {
	// Version, when set, must equal the current event version (optimistic concurrency).
	Version               *int64      `json:"version"`
	Title                 *string     `json:"title"`
	Description           *string     `json:"description"`
	StartsAt              *time.Time  `json:"starts_at"`
	EndsAt                *time.Time  `json:"ends_at"`
	AllDay                *bool       `json:"all_day"`
	Timezone              *string     `json:"timezone"`
	SiteID                *string     `json:"site_id"`
	Location              *string     `json:"location"`
	ItemIDs               *[]string   `json:"item_ids"`
	ProjectID             *string     `json:"project_id"`
	Visibility            *string     `json:"visibility"`
	ExternalGuestsAllowed *bool       `json:"external_guests_allowed"`
	Recurrence            *Recurrence `json:"recurrence"`
	Invitees              *Invitees   `json:"invitees"`
	InviteReadPrivate     *bool       `json:"invite_read_private_holders"`
	ShowAsBusy            *bool       `json:"show_as_busy"`
}

// Apply returns d patched with p and the names of the fields set by the patch.
func (p Patch) Apply(d Details) (Details, []string) {
	var fields []string
	set := func(name string, ok bool, apply func()) {
		if ok {
			apply()
			fields = append(fields, name)
		}
	}
	set("title", p.Title != nil, func() { d.Title = *p.Title })
	set("description", p.Description != nil, func() { d.Description = *p.Description })
	set("starts_at", p.StartsAt != nil, func() { d.StartsAt = *p.StartsAt })
	set("ends_at", p.EndsAt != nil, func() { d.EndsAt = *p.EndsAt })
	set("all_day", p.AllDay != nil, func() { d.AllDay = *p.AllDay })
	set("timezone", p.Timezone != nil, func() { d.Timezone = *p.Timezone })
	set("site_id", p.SiteID != nil, func() { d.SiteID = *p.SiteID })
	set("location", p.Location != nil, func() { d.Location = *p.Location })
	set("item_ids", p.ItemIDs != nil, func() { d.ItemIDs = *p.ItemIDs })
	set("project_id", p.ProjectID != nil, func() { d.ProjectID = *p.ProjectID })
	set("visibility", p.Visibility != nil, func() { d.Visibility = *p.Visibility })
	set("external_guests_allowed", p.ExternalGuestsAllowed != nil, func() { d.ExternalGuestsAllowed = *p.ExternalGuestsAllowed })
	set("recurrence", p.Recurrence != nil, func() { d.Recurrence = p.Recurrence })
	set("invitees", p.Invitees != nil, func() { d.Invitees = *p.Invitees })
	set("invite_read_private_holders", p.InviteReadPrivate != nil, func() {
		v := *p.InviteReadPrivate
		d.InviteReadPrivateHolders = &v
	})
	set("show_as_busy", p.ShowAsBusy != nil, func() { d.ShowAsBusy = *p.ShowAsBusy })
	return d, fields
}

// normalize cleans d in place (defaults, trimmed text, aligned times, canonical rule) and validates it.
func normalize(d *Details, defaultTZ string) (recurrence.Series, error) {
	f := map[string]string{}
	d.Title, d.Description, d.Location = strings.TrimSpace(d.Title), strings.TrimSpace(d.Description), strings.TrimSpace(d.Location)
	d.SiteID, d.ProjectID = strings.TrimSpace(d.SiteID), strings.TrimSpace(d.ProjectID)
	textLen := func(field, v string, lo, hi int) {
		if n := utf8.RuneCountInString(v); n < lo || n > hi || !utf8.ValidString(v) {
			f[field] = "length"
		}
	}
	textLen("title", d.Title, 1, MaxTitle)
	textLen("description", d.Description, 0, MaxDescription)
	textLen("location", d.Location, 0, MaxLocation)
	if !slugRe.MatchString(d.SiteID) {
		f["site_id"] = "invalid"
	}
	if d.ProjectID != "" && !ids.Valid(d.ProjectID) {
		f["project_id"] = "invalid"
	}
	if d.Visibility == "" {
		d.Visibility = Private
	}
	if d.Visibility != Public && d.Visibility != Private {
		f["visibility"] = "oneof"
	}
	d.ItemIDs = compact(d.ItemIDs)
	if len(d.ItemIDs) > MaxItems || slices.ContainsFunc(d.ItemIDs, func(s string) bool { return !ids.Valid(s) }) {
		f["item_ids"] = "invalid"
	}
	normalizeInvitees(&d.Invitees, f)
	if d.Timezone == "" {
		d.Timezone = defaultTZ
	}
	loc, err := time.LoadLocation(d.Timezone)
	if err != nil || d.Timezone == "Local" {
		f["timezone"] = "invalid"
		loc = time.UTC
	}
	alignTimes(d, loc)
	if d.StartsAt.IsZero() {
		f["starts_at"] = "required"
	}
	if dur := d.EndsAt.Sub(d.StartsAt); dur <= 0 || dur > MaxDuration {
		f["ends_at"] = "range"
	}
	s := recurrence.Series{Start: d.StartsAt, End: d.EndsAt, AllDay: d.AllDay, Location: loc}
	if err := normalizeRecurrence(d, &s); err != nil {
		f["recurrence"] = err.Error()
	}
	if len(f) > 0 {
		return s, problem.Validation(f)
	}
	return s, nil
}

// alignTimes truncates to the second; all-day events span whole local days.
func alignTimes(d *Details, loc *time.Location) {
	d.StartsAt, d.EndsAt = d.StartsAt.Truncate(time.Second).UTC(), d.EndsAt.Truncate(time.Second).UTC()
	if !d.AllDay || d.StartsAt.IsZero() {
		return
	}
	start := midnight(d.StartsAt, loc)
	end := midnight(d.EndsAt, loc)
	if !end.Equal(d.EndsAt) {
		end = end.AddDate(0, 0, 1)
	}
	if !end.After(start) {
		end = start.AddDate(0, 0, 1)
	}
	d.StartsAt, d.EndsAt = start.UTC(), end.UTC()
}

func midnight(t time.Time, loc *time.Location) time.Time {
	l := t.In(loc)
	return time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, loc)
}

func normalizeRecurrence(d *Details, s *recurrence.Series) error {
	if d.Recurrence == nil || strings.TrimSpace(d.Recurrence.RRule) == "" {
		d.Recurrence = nil
		return nil
	}
	rule, err := recurrence.Normalize(d.Recurrence.RRule, d.AllDay, s.Location)
	if err != nil {
		return errors.New("invalid_rrule")
	}
	if len(d.Recurrence.ExDates) > MaxExDates {
		return errors.New("too_many_exdates")
	}
	ex := make([]time.Time, 0, len(d.Recurrence.ExDates))
	for _, t := range d.Recurrence.ExDates {
		t = t.Truncate(time.Second).UTC()
		if d.AllDay {
			t = midnight(t, s.Location).UTC()
		}
		if !slices.ContainsFunc(ex, t.Equal) {
			ex = append(ex, t)
		}
	}
	slices.SortFunc(ex, time.Time.Compare)
	d.Recurrence = &Recurrence{RRule: rule, ExDates: ex}
	s.RRule, s.ExDates = rule, ex
	if s.Start.IsZero() {
		return nil
	}
	if err := s.Validate(); err != nil {
		return errors.New("start_not_in_rule")
	}
	return nil
}

func compact(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s = strings.TrimSpace(s); s != "" && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}
