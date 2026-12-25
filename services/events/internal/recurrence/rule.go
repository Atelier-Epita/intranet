package recurrence

import (
	"fmt"
	"time"

	"github.com/teambition/rrule-go"
)

// rule builds the iterator of the series. A non-zero to stops it there. A non-zero from starts it shortly
// before the first occurrence that may overlap from, so that the cost does not depend on the age of the
// series; a rule with COUNT always starts at its first occurrence.
func (s Series) rule(from, to time.Time) (*rrule.RRule, error) {
	opt, err := rrule.StrToROptionInLocation(s.RRule, s.Location)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	compact(opt)
	opt.Dtstart = s.Start.In(s.Location)
	if last := to.Add(-time.Nanosecond); !to.IsZero() && (opt.Until.IsZero() || last.Before(opt.Until)) {
		opt.Until = last
	}
	r, err := rrule.NewRRule(*opt)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	if from.IsZero() || opt.Count > 0 {
		return r, nil
	}
	start, ok := s.skipTo(from.Add(-s.End.Sub(s.Start)-48*time.Hour), opt.Freq, max(opt.Interval, 1))
	if !ok {
		return r, nil
	}
	// The parts derived from the first occurrence must not follow the new start.
	next := r.Options
	setDefault(&next.Byhour, r.OrigOptions.Dtstart.Hour())
	setDefault(&next.Byminute, r.OrigOptions.Dtstart.Minute())
	setDefault(&next.Bysecond, r.OrigOptions.Dtstart.Second())
	next.Dtstart = start
	return rrule.NewRRule(next)
}

// skipTo returns the noon of a day beginning a period of the rule, at least one whole period before target; ok
// is false when the series is too recent to skip anything.
func (s Series) skipTo(target time.Time, freq rrule.Frequency, interval int) (time.Time, bool) {
	a, b := s.Start.In(s.Location), target.In(s.Location)
	y, m, d := a.Date()
	months := (b.Year()-y)*12 + int(b.Month()-m)
	var n int
	var at func(n int, loc *time.Location) time.Time
	switch freq {
	case rrule.YEARLY:
		n = (b.Year() - y) / interval
		at = func(n int, loc *time.Location) time.Time { return time.Date(y+n*interval, 1, 1, 12, 0, 0, 0, loc) }
	case rrule.MONTHLY:
		n = months / interval
		at = func(n int, loc *time.Location) time.Time {
			return time.Date(y, m+time.Month(n*interval), 1, 12, 0, 0, 0, loc)
		}
	default:
		step := interval
		if freq == rrule.WEEKLY {
			step *= 7
		}
		n = daysBetween(a, b) / step
		at = func(n int, loc *time.Location) time.Time { return time.Date(y, m, d+n*step, 12, 0, 0, 0, loc) }
	}
	for n--; n > 0; n-- {
		// A few zones once skipped a whole day: starting on another one would shift the periods.
		if t := at(n, s.Location); t.Day() == at(n, time.UTC).Day() {
			return t, true
		}
	}
	return time.Time{}, false
}

func setDefault(list *[]int, v int) {
	if len(*list) == 0 {
		*list = []int{v}
	}
}

// compact removes the repeated values of the lists: rules stored before the write limits may hold many.
func compact(opt *rrule.ROption) {
	for _, l := range []*[]int{&opt.Bysetpos, &opt.Bymonth, &opt.Bymonthday, &opt.Byyearday, &opt.Byweekno,
		&opt.Byhour, &opt.Byminute, &opt.Bysecond} {
		*l = unique(*l)
	}
	opt.Byweekday = unique(opt.Byweekday)
}

func unique[T comparable](in []T) []T {
	seen := map[T]bool{}
	var out []T
	for _, v := range in {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}
