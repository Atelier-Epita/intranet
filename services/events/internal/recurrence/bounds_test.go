package recurrence

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestNormalizeRefusesCostlyRules(t *testing.T) {
	for _, r := range []string{"FREQ=DAILY;BYHOUR=9,14", "FREQ=DAILY;BYMINUTE=0,30", "FREQ=WEEKLY;BYSECOND=0,1", "FREQ=DAILY;COUNT=10001",
		"FREQ=DAILY;BYHOUR=9,9", "FREQ=DAILY;BYMONTHDAY=1" + strings.Repeat(",1", 300)} {
		if _, err := Normalize(r, false, paris); !errors.Is(err, ErrInvalid) {
			t.Errorf("%.40s accepted: %v", r, err)
		}
	}
	if _, err := Normalize("FREQ=DAILY;BYHOUR=9;BYMINUTE=30", false, paris); err != nil {
		t.Errorf("single time refused: %v", err)
	}
}

// Old and dense series, stored before the write limits, are expanded in a time that does not depend on their age.
func TestBetweenIsBounded(t *testing.T) {
	// Healthy rules take up to a few seconds under the race detector on a busy CI runner, unbounded ones far longer.
	const limit = 15 * time.Second
	var minutes []string
	for i := range 60 {
		minutes = append(minutes, strconv.Itoa(i))
	}
	all := strings.Join(minutes, ",")
	hours := strings.Join(minutes[:24], ",")
	from := at(2026, 10, 1, 0, 0)
	for _, rule := range []string{"FREQ=DAILY", "FREQ=DAILY;BYHOUR=" + hours + ";BYMINUTE=0,15,30,45",
		"FREQ=DAILY;BYHOUR=" + hours + ";BYMINUTE=" + all + ";BYSECOND=" + all,
		"FREQ=DAILY;COUNT=1000000000;BYHOUR=" + hours + ";BYMINUTE=" + all + ";BYSECOND=" + all,
		"FREQ=DAILY;BYMONTH=2;BYMONTHDAY=30", "FREQ=DAILY;BYMONTHDAY=1" + strings.Repeat(",1", 300000)} {
		s := Series{Start: at(1, 1, 1, 0, 0), End: at(1, 1, 1, 1, 0), Location: paris, RRule: rule}
		begin := time.Now()
		occ, err := s.Between(from, from.AddDate(1, 0, 0), 0)
		if took := time.Since(begin); err != nil || len(occ) > MaxExpansion || took > limit {
			t.Errorf("%.60s: %d occurrences in %v, %v", rule, len(occ), took, err)
		}
	}
}

// Skipping the past gives the same occurrences as scanning the series from its start.
func TestBetweenSkipsWithoutChangingTheOccurrences(t *testing.T) {
	apia, err := time.LoadLocation("Pacific/Apia") // skipped 2011-12-30
	if err != nil {
		t.Fatal(err)
	}
	for _, loc := range []*time.Location{paris, apia, time.UTC} {
		for _, start := range []time.Time{time.Date(2009, 1, 31, 2, 30, 0, 0, loc), time.Date(2008, 2, 29, 0, 0, 0, 0, loc),
			time.Date(2010, 12, 26, 23, 59, 0, 0, loc)} {
			for _, rule := range []string{"FREQ=DAILY", "FREQ=DAILY;INTERVAL=3", "FREQ=DAILY;INTERVAL=2;BYDAY=MO,TU", "FREQ=WEEKLY", "FREQ=WEEKLY;INTERVAL=3",
				"FREQ=WEEKLY;INTERVAL=2;BYDAY=SU,MO", "FREQ=WEEKLY;INTERVAL=2;WKST=SU;BYDAY=SU,MO", "FREQ=MONTHLY", "FREQ=MONTHLY;INTERVAL=5",
				"FREQ=MONTHLY;BYDAY=-1FR", "FREQ=MONTHLY;BYDAY=MO,TU,WE,TH,FR;BYSETPOS=-1", "FREQ=YEARLY", "FREQ=YEARLY;INTERVAL=3",
				"FREQ=YEARLY;BYWEEKNO=1;BYDAY=MO", "FREQ=YEARLY;BYYEARDAY=-1,1", "FREQ=DAILY;UNTIL=20150601T000000Z", "FREQ=DAILY;BYHOUR=1,22"} {
				s := Series{Start: start, End: start.Add(50 * time.Hour), Location: loc, RRule: rule}
				var all []Occurrence
				if _, err := s.each(time.Time{}, time.Date(2017, 1, 1, 0, 0, 0, 0, loc), func(o Occurrence) bool {
					all = append(all, o)
					return true
				}); err != nil {
					t.Fatal(err)
				}
				for from := time.Date(2008, 1, 5, 13, 0, 0, 0, loc); from.Year() < 2016; from = from.AddDate(0, 1, 9) {
					to := from.AddDate(0, 3, 0)
					var want []Occurrence
					for _, o := range all {
						if o.Start.Before(to) && o.End.After(from) {
							want = append(want, o)
						}
					}
					got, err := s.Between(from, to, 0)
					if err != nil || !slices.EqualFunc(got, want, func(a, b Occurrence) bool { return a.Start.Equal(b.Start) && a.End.Equal(b.End) }) {
						t.Fatalf("%s %s from %s: got %d, want %d occurrences (%v)", rule, start, from, len(got), len(want), err)
					}
				}
			}
		}
	}
}
