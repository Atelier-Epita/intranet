package recurrence

import (
	"errors"
	"testing"
	"time"
)

var paris, _ = time.LoadLocation("Europe/Paris")

func at(y int, m time.Month, d, h, mi int) time.Time { return time.Date(y, m, d, h, mi, 0, 0, paris) }

func TestNormalize(t *testing.T) {
	cases := []struct {
		in     string
		allDay bool
		want   string
	}{
		{"rrule:freq=weekly;byday=tu", false, "FREQ=WEEKLY;BYDAY=TU"},
		{"FREQ=WEEKLY;UNTIL=20261231T230000Z", false, "FREQ=WEEKLY;UNTIL=20261231T230000Z"},
		{"FREQ=DAILY;UNTIL=20261231", false, "FREQ=DAILY;UNTIL=20261231T225959Z"},
		{"FREQ=DAILY;UNTIL=20261231T120000", false, "FREQ=DAILY;UNTIL=20261231T110000Z"},
		{"FREQ=YEARLY;UNTIL=20301231T230000Z", true, "FREQ=YEARLY;UNTIL=20310101"},
		{"FREQ=MONTHLY;INTERVAL=2;COUNT=5;BYDAY=1SA", false, "FREQ=MONTHLY;INTERVAL=2;COUNT=5;BYDAY=+1SA"},
	}
	for _, c := range cases {
		got, err := Normalize(c.in, c.allDay, paris)
		if err != nil || got != c.want {
			t.Errorf("Normalize(%q) = %q, %v; want %q", c.in, got, err, c.want)
		}
	}
	bad := []string{"", "FREQ=HOURLY", "FREQ=WEEKLY;COUNT=2;UNTIL=20261231", "DTSTART:20260101T000000Z\nRRULE:FREQ=DAILY",
		"FREQ=YEARLY;BYEASTER=1", "FREQ=DAILY;BYMONTH=13", "FREQ=DAILY;COUNT=-1", "FREQ=DAILY;FOO=1", "BYDAY=MO"}
	for _, b := range bad {
		if _, err := Normalize(b, false, paris); !errors.Is(err, ErrInvalid) {
			t.Errorf("Normalize(%q) err = %v", b, err)
		}
	}
	if _, err := Normalize("FREQ=DAILY;BYHOUR=10", true, paris); !errors.Is(err, ErrInvalid) {
		t.Error("all-day BYHOUR accepted")
	}
}

// TestDSTWeekly checks that a weekly 18:00 event keeps its wall-clock time across both DST transitions.
func TestDSTWeekly(t *testing.T) {
	s := Series{Start: at(2026, 3, 17, 18, 0), End: at(2026, 3, 17, 20, 0), Location: paris, RRule: "FREQ=WEEKLY"}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	occ, err := s.Between(at(2026, 3, 20, 0, 0), at(2026, 4, 5, 0, 0), 0)
	if err != nil || len(occ) != 2 {
		t.Fatalf("occurrences: %v %v", occ, err)
	}
	// 2026-03-29 is the spring-forward Sunday: offsets change from +01:00 to +02:00.
	if occ[0].Start.UTC().Hour() != 17 || occ[1].Start.UTC().Hour() != 16 {
		t.Fatalf("UTC hours %v %v", occ[0].Start.UTC(), occ[1].Start.UTC())
	}
	for _, o := range occ {
		if l := o.Start.In(paris); l.Hour() != 18 || o.End.Sub(o.Start) != 2*time.Hour {
			t.Fatalf("wall clock %v", l)
		}
	}
	autumn, _ := s.Between(at(2026, 10, 20, 0, 0), at(2026, 11, 1, 0, 0), 0)
	if len(autumn) != 2 || autumn[0].Start.UTC().Hour() != 16 || autumn[1].Start.UTC().Hour() != 17 {
		t.Fatalf("autumn %v", autumn)
	}
}

func TestDSTDailyAcrossNight(t *testing.T) {
	// An event inside the skipped hour is moved forward, never dropped.
	s := Series{Start: at(2026, 3, 28, 2, 30), End: at(2026, 3, 28, 3, 0), Location: paris, RRule: "FREQ=DAILY;COUNT=3"}
	occ, err := s.Between(at(2026, 3, 1, 0, 0), at(2026, 4, 1, 0, 0), 0)
	if err != nil || len(occ) != 3 {
		t.Fatalf("%v %v", occ, err)
	}
	if occ[1].Start.In(paris).Hour() != 3 {
		t.Fatalf("gap hour %v", occ[1].Start.In(paris))
	}
}

func TestAllDayAcrossDST(t *testing.T) {
	start := at(2026, 10, 24, 0, 0)
	s := Series{Start: start, End: start.AddDate(0, 0, 2), AllDay: true, Location: paris, RRule: "FREQ=DAILY;COUNT=3"}
	occ, err := s.Between(start, at(2026, 11, 1, 0, 0), 0)
	if err != nil || len(occ) != 3 {
		t.Fatalf("%v %v", occ, err)
	}
	// The occurrence spanning the autumn change lasts 49 hours but ends at local midnight.
	if e := occ[1].End.In(paris); e.Hour() != 0 || e.Day() != 27 || occ[1].End.Sub(occ[1].Start) != 49*time.Hour {
		t.Fatalf("all-day end %v", e)
	}
	end, ok, err := s.LastEnd()
	if err != nil || !ok || !end.Equal(at(2026, 10, 28, 0, 0)) {
		t.Fatalf("last end %v %v %v", end, ok, err)
	}
}

func TestExDatesAndWindow(t *testing.T) {
	s := Series{Start: at(2026, 10, 6, 18, 0), End: at(2026, 10, 6, 19, 0), Location: paris, RRule: "FREQ=WEEKLY",
		ExDates: []time.Time{at(2026, 10, 13, 18, 0)}}
	occ, _ := s.Between(at(2026, 10, 1, 0, 0), at(2026, 10, 31, 0, 0), 0)
	if len(occ) != 3 || !occ[1].Start.Equal(at(2026, 10, 20, 18, 0)) {
		t.Fatalf("exdate %v", occ)
	}
	occ, _ = s.Between(at(2026, 10, 1, 0, 0), at(2027, 10, 1, 0, 0), 2)
	if len(occ) != 2 {
		t.Fatal("limit")
	}
	// An occurrence overlapping the window start is included.
	occ, _ = s.Between(at(2026, 10, 6, 18, 30), at(2026, 10, 7, 0, 0), 0)
	if len(occ) != 1 {
		t.Fatalf("overlap %v", occ)
	}
	if _, ok, _ := s.LastEnd(); ok {
		t.Fatal("infinite series has an end")
	}
	ad := Series{Start: at(2026, 10, 6, 0, 0), End: at(2026, 10, 7, 0, 0), AllDay: true, Location: paris,
		RRule: "FREQ=DAILY;COUNT=3", ExDates: []time.Time{at(2026, 10, 7, 15, 0)}}
	if occ, _ := ad.Between(at(2026, 10, 1, 0, 0), at(2026, 10, 31, 0, 0), 0); len(occ) != 2 {
		t.Fatalf("all-day exdate %v", occ)
	}
}

func TestSingleAndValidate(t *testing.T) {
	s := Series{Start: at(2026, 10, 6, 18, 0), End: at(2026, 10, 6, 19, 0), Location: paris}
	if s.Validate() != nil || s.Recurring() {
		t.Fatal("single")
	}
	if occ, _ := s.Between(at(2026, 10, 6, 19, 0), at(2026, 10, 7, 0, 0), 0); len(occ) != 0 {
		t.Fatal("ended occurrence returned")
	}
	if end, ok, _ := s.LastEnd(); !ok || !end.Equal(s.End) {
		t.Fatal("single end")
	}
	s.RRule = "FREQ=WEEKLY;BYDAY=WE" // 2026-10-06 is a Tuesday.
	if err := s.Validate(); !errors.Is(err, ErrInvalid) {
		t.Fatalf("unsynchronised start accepted: %v", err)
	}
	s.RRule = "FREQ=WEEKLY;BYDAY=FOO"
	if err := s.Validate(); err == nil {
		t.Fatal("bad rule")
	}
	if _, err := s.Between(s.Start, s.End, 0); err == nil {
		t.Fatal("bad rule expansion")
	}
	if _, _, err := (Series{RRule: "FREQ=DAILY;COUNT=x", Location: paris}).LastEnd(); err == nil {
		t.Fatal("bad count")
	}
	s.RRule = "FREQ=DAILY;BYMONTH=13"
	if s.Validate() == nil {
		t.Fatal("bounds")
	}
}

func TestLastEndLongSeries(t *testing.T) {
	s := Series{Start: at(2026, 1, 1, 9, 0), End: at(2026, 1, 1, 10, 0), Location: paris,
		RRule: "FREQ=DAILY;COUNT=20000"}
	if _, ok, err := s.LastEnd(); ok || err != nil {
		t.Fatal("too long series must be treated as infinite")
	}
	s.RRule = "FREQ=DAILY;UNTIL=20260110T230000Z"
	if end, ok, _ := s.LastEnd(); !ok || !end.Equal(at(2026, 1, 10, 10, 0)) {
		t.Fatalf("until end %v", end)
	}
	if DaysBetween(at(2026, 3, 28, 0, 0), at(2026, 3, 30, 0, 0)) != 2 {
		t.Fatal("days")
	}
	if ExKeyDate(at(2026, 3, 28, 0, 0), paris) != "20260328" {
		t.Fatal("date key")
	}
}
