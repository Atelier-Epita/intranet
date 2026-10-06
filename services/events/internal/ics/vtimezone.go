package ics

import (
	"fmt"
	"time"
)

const localFormat = "20060102T150405"

// transition is a change of UTC offset.
type transition struct {
	at       time.Time
	from, to int
	name     string
	dst      bool
}

// wall returns the local onset time, expressed in the offset in force before the change.
func (t transition) wall() time.Time { return t.at.UTC().Add(time.Duration(t.from) * time.Second) }

// yearRule is a yearly "nth weekday of month at time" onset.
type yearRule struct {
	month   time.Month
	weekday time.Weekday
	nth     int // 1..4, or -1 for the last one
	clock   time.Duration
}

var dayNames = [...]string{"SU", "MO", "TU", "WE", "TH", "FR", "SA"}

func (r yearRule) rrule() string {
	return fmt.Sprintf("FREQ=YEARLY;BYMONTH=%d;BYDAY=%d%s", r.month, r.nth, dayNames[r.weekday])
}

// on returns the local onset of the rule in year y.
func (r yearRule) on(y int) time.Time {
	if r.nth > 0 {
		d := time.Date(y, r.month, 1, 0, 0, 0, 0, time.UTC)
		d = d.AddDate(0, 0, (int(r.weekday)-int(d.Weekday())+7)%7+7*(r.nth-1))
		return d.Add(r.clock)
	}
	d := time.Date(y, r.month+1, 0, 0, 0, 0, 0, time.UTC)
	d = d.AddDate(0, 0, -((int(d.Weekday()) - int(r.weekday) + 7) % 7))
	return d.Add(r.clock)
}

// candidates returns the rules that describe a transition onset.
func candidates(t transition) []yearRule {
	w := t.wall()
	day := time.Date(w.Year(), w.Month(), w.Day(), 0, 0, 0, 0, time.UTC)
	r := yearRule{month: w.Month(), weekday: w.Weekday(), nth: (w.Day()-1)/7 + 1, clock: w.Sub(day)}
	last := r
	last.nth = -1
	if w.AddDate(0, 0, 7).Month() != w.Month() {
		return []yearRule{last, r}
	}
	return []yearRule{r}
}

// transitionsIn lists the offset changes of loc in [from, to).
func transitionsIn(loc *time.Location, from, to time.Time) []transition {
	var out []transition
	t := from.In(loc)
	for {
		_, end := t.ZoneBounds()
		if end.IsZero() || !end.Before(to) {
			return out
		}
		_, before := end.Add(-time.Second).Zone()
		name, after := end.Zone()
		out = append(out, transition{at: end, from: before, to: after, name: name, dst: end.IsDST()})
		t = end
	}
}

func offset(sec int) string {
	sign := '+'
	if sec < 0 {
		sign, sec = '-', -sec
	}
	return fmt.Sprintf("%c%02d%02d", sign, sec/3600, sec%3600/60)
}

func component(t transition) string {
	if t.dst {
		return "DAYLIGHT"
	}
	return "STANDARD"
}

// matches reports whether the rules predict exactly the transitions of a year.
func matches(rules []yearRule, ref, year []transition) bool {
	if len(year) != len(rules) {
		return false
	}
	for i, r := range rules {
		if !r.on(year[i].wall().Year()).Equal(year[i].wall()) || year[i].from != ref[i].from || year[i].to != ref[i].to {
			return false
		}
	}
	return true
}

// writeTimezone writes a VTIMEZONE covering [fromYear, toYear]: yearly rules for the
// longest recent period they hold, explicit observances before it.
func writeTimezone(w *writer, loc *time.Location, fromYear, toYear int) {
	w.raw("BEGIN:VTIMEZONE")
	w.prop("TZID", loc.String())
	byYear := map[int][]transition{}
	for y := fromYear; y <= toYear; y++ {
		byYear[y] = transitionsIn(loc, time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(y+1, 1, 1, 0, 0, 0, 0, time.UTC))
	}
	ref := byYear[toYear]
	rules := ruleSet(ref, byYear[toYear-1])
	ruleFrom := toYear + 1
	if rules != nil {
		for ruleFrom > fromYear && matches(rules, ref, byYear[ruleFrom-1]) {
			ruleFrom--
		}
	}
	n := 0
	for y := fromYear; y < ruleFrom; y++ {
		for _, t := range byYear[y] {
			observance(w, t, "")
			n++
		}
	}
	if ruleFrom <= toYear {
		for i, t := range byYear[ruleFrom] {
			observance(w, t, rules[i].rrule())
			n++
		}
	}
	if n == 0 {
		name, off := time.Date(fromYear, 1, 1, 0, 0, 0, 0, loc).Zone()
		observance(w, transition{at: time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC).Add(-time.Duration(off) * time.Second),
			from: off, to: off, name: name}, "")
	}
	w.raw("END:VTIMEZONE")
}

// ruleSet derives one yearly rule per transition of ref that also holds for prev, or nil.
func ruleSet(ref, prev []transition) []yearRule {
	if len(ref) == 0 || len(ref) != len(prev) {
		return nil
	}
	out := make([]yearRule, len(ref))
	for i, t := range ref {
		found := false
		for _, c := range candidates(t) {
			if c.on(prev[i].wall().Year()).Equal(prev[i].wall()) {
				out[i], found = c, true
				break
			}
		}
		if !found {
			return nil
		}
	}
	return out
}

func observance(w *writer, t transition, rule string) {
	c := component(t)
	w.raw("BEGIN:" + c)
	w.prop("DTSTART", t.wall().Format(localFormat))
	w.prop("TZOFFSETFROM", offset(t.from))
	w.prop("TZOFFSETTO", offset(t.to))
	if rule != "" {
		w.prop("RRULE", rule)
	}
	w.text("TZNAME", t.name)
	w.raw("END:" + c)
}
