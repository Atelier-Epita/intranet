// Package recurrence expands RFC 5545 schedules (RRULE and EXDATE) in a time zone.
//
// Occurrences keep their local wall-clock time across DST transitions: a weekly
// event at 18:00 Europe/Paris stays at 18:00 local time in summer and winter.
package recurrence

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	_ "time/tzdata" // DST-correct expansion without a system tz database.

	"github.com/teambition/rrule-go"
)

// ErrInvalid is returned for unsupported or malformed rules.
var ErrInvalid = errors.New("recurrence: invalid rule")

// MaxExpansion bounds the occurrences scanned to compute the end of a finite series.
const MaxExpansion = 10000

const dateFormat = "20060102"

// Series is one occurrence, or a recurrence rule starting at the first occurrence.
type Series struct {
	Start    time.Time
	End      time.Time
	AllDay   bool
	Location *time.Location
	// RRule is a normalised rule (see Normalize); empty for a single occurrence.
	RRule   string
	ExDates []time.Time
}

// Occurrence is one instance of a series.
type Occurrence struct {
	Start time.Time
	End   time.Time
}

// Recurring reports whether the series has a rule.
func (s Series) Recurring() bool { return s.RRule != "" }

// Normalize validates rule and returns its canonical form: no DTSTART, frequency at least daily,
// UNTIL in UTC (timed events) or as a date (all-day events).
func Normalize(rule string, allDay bool, loc *time.Location) (string, error) {
	rule = strings.ToUpper(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(rule), "RRULE:")))
	if rule == "" || strings.ContainsAny(rule, "\r\n") || strings.Contains(rule, "DTSTART") {
		return "", fmt.Errorf("%w: expected a single RRULE value", ErrInvalid)
	}
	opt, err := rrule.StrToROptionInLocation(rule, loc)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	if err := check(opt, allDay); err != nil {
		return "", err
	}
	if !opt.Until.IsZero() && !allDay && dateOnlyUntil(rule) {
		opt.Until = opt.Until.AddDate(0, 0, 1).Add(-time.Second)
	}
	until := opt.Until
	opt.Until = time.Time{}
	parts := strings.Split(opt.RRuleString(), ";")
	if !until.IsZero() {
		v := until.UTC().Format(rrule.DateTimeFormat)
		if allDay {
			v = until.In(loc).Format(dateFormat)
		}
		parts = slices.Insert(parts, 1, "UNTIL="+v)
	}
	return strings.Join(parts, ";"), nil
}

func check(opt *rrule.ROption, allDay bool) error {
	switch {
	case opt.Freq > rrule.DAILY:
		return fmt.Errorf("%w: frequency must be DAILY, WEEKLY, MONTHLY or YEARLY", ErrInvalid)
	case opt.Count < 0 || opt.Interval < 0 || opt.Interval > 1000:
		return fmt.Errorf("%w: COUNT and INTERVAL must be positive", ErrInvalid)
	case opt.Count > 0 && !opt.Until.IsZero():
		return fmt.Errorf("%w: COUNT and UNTIL are exclusive", ErrInvalid)
	case len(opt.Byeaster) > 0:
		return fmt.Errorf("%w: BYEASTER is not supported", ErrInvalid)
	case allDay && (len(opt.Byhour) > 0 || len(opt.Byminute) > 0 || len(opt.Bysecond) > 0):
		return fmt.Errorf("%w: all-day events cannot use BYHOUR, BYMINUTE or BYSECOND", ErrInvalid)
	}
	if _, err := rrule.NewRRule(*opt); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	return nil
}

func dateOnlyUntil(rule string) bool {
	for p := range strings.SplitSeq(rule, ";") {
		if v, ok := strings.CutPrefix(p, "UNTIL="); ok {
			return len(v) == len(dateFormat)
		}
	}
	return false
}

// rule builds the iterator anchored on the series start.
func (s Series) rule() (*rrule.RRule, error) {
	opt, err := rrule.StrToROptionInLocation(s.RRule, s.Location)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	opt.Dtstart = s.Start.In(s.Location)
	r, err := rrule.NewRRule(*opt)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	return r, nil
}

// Validate checks the rule and that the series start is its first occurrence.
func (s Series) Validate() error {
	if !s.Recurring() {
		return nil
	}
	r, err := s.rule()
	if err != nil {
		return err
	}
	first, ok := r.Iterator()()
	if !ok || !first.Equal(s.Start) {
		return fmt.Errorf("%w: the start must be the first occurrence of the rule", ErrInvalid)
	}
	return nil
}

// endOf returns the end of the occurrence starting at start.
func (s Series) endOf(start time.Time) time.Time {
	if !s.AllDay {
		return start.Add(s.End.Sub(s.Start))
	}
	days := DaysBetween(s.Start.In(s.Location), s.End.In(s.Location))
	l := start.In(s.Location)
	return time.Date(l.Year(), l.Month(), l.Day()+days, 0, 0, 0, 0, s.Location)
}

// DaysBetween returns the number of calendar days from a to b (both in the same location).
func DaysBetween(a, b time.Time) int {
	ua := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC)
	ub := time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
	return int(ub.Sub(ua).Hours() / 24)
}

// exKey identifies an occurrence start for EXDATE matching.
func (s Series) exKey(t time.Time) string {
	if s.AllDay {
		return t.In(s.Location).Format(dateFormat)
	}
	return t.UTC().Format(rrule.DateTimeFormat)
}

func (s Series) excluded() map[string]bool {
	out := make(map[string]bool, len(s.ExDates))
	for _, d := range s.ExDates {
		out[s.exKey(d)] = true
	}
	return out
}

// each calls fn for every non-excluded occurrence in order until fn returns false.
// It returns false when more than limit occurrences were scanned.
func (s Series) each(limit int, fn func(Occurrence) bool) (bool, error) {
	if !s.Recurring() {
		fn(Occurrence{Start: s.Start, End: s.End})
		return true, nil
	}
	r, err := s.rule()
	if err != nil {
		return false, err
	}
	ex := s.excluded()
	next := r.Iterator()
	for n := 0; ; n++ {
		t, ok := next()
		if !ok {
			return true, nil
		}
		if limit > 0 && n >= limit {
			return false, nil
		}
		if ex[s.exKey(t)] {
			continue
		}
		if !fn(Occurrence{Start: t, End: s.endOf(t)}) {
			return true, nil
		}
	}
}

// Between returns the occurrences overlapping [from, to), sorted by start, at most limit (0: no limit).
func (s Series) Between(from, to time.Time, limit int) ([]Occurrence, error) {
	var out []Occurrence
	_, err := s.each(0, func(o Occurrence) bool {
		if !o.Start.Before(to) {
			return false
		}
		if o.End.After(from) {
			out = append(out, o)
		}
		return limit <= 0 || len(out) < limit
	})
	return out, err
}

// LastEnd returns the end of the last occurrence; ok is false for infinite series
// (or series too long to scan, treated as infinite).
func (s Series) LastEnd() (time.Time, bool, error) {
	if !s.Recurring() {
		return s.End, true, nil
	}
	if !strings.Contains(s.RRule, "COUNT=") && !strings.Contains(s.RRule, "UNTIL=") {
		return time.Time{}, false, nil
	}
	last := s.End
	finite, err := s.each(MaxExpansion, func(o Occurrence) bool {
		last = o.End
		return true
	})
	if err != nil || !finite {
		return time.Time{}, false, err
	}
	return last, true, nil
}

// ExKeyDate formats an all-day EXDATE value.
func ExKeyDate(t time.Time, loc *time.Location) string { return t.In(loc).Format(dateFormat) }
