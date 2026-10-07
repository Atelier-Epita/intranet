package ics

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	ical "github.com/arran4/golang-ical"
)

var paris, _ = time.LoadLocation("Europe/Paris")

func render(t *testing.T, c Calendar) (string, *ical.Calendar) {
	t.Helper()
	var buf bytes.Buffer
	if err := Write(&buf, c); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, l := range strings.Split(strings.TrimSuffix(out, "\r\n"), "\r\n") {
		if len(l) > maxLine {
			t.Fatalf("line longer than 75 octets: %q", l)
		}
		if strings.Contains(l, "\n") {
			t.Fatalf("bare LF in %q", l)
		}
	}
	cal, err := ical.ParseCalendar(strings.NewReader(out))
	if err != nil {
		t.Fatalf("parse back: %v\n%s", err, out)
	}
	return out, cal
}

func TestWriteParsesBack(t *testing.T) {
	now := time.Date(2026, 10, 6, 12, 0, 0, 0, time.UTC)
	start := time.Date(2026, 10, 6, 18, 0, 0, 0, paris)
	desc := "Atelier découverte : soudure, impression 3D; apportez vos projets !\nÀ bientôt " + strings.Repeat("é", 80)
	c := Calendar{Name: "Atelier", TZ: paris, Now: now, Events: []Event{
		{UID: "01J@x", Summary: "Soirée, makers", Description: desc, Location: "Salle 1", URL: "https://x/e/1",
			Start: start, End: start.Add(2 * time.Hour), TZ: paris, RRule: "FREQ=WEEKLY;BYDAY=TU",
			ExDates: []time.Time{start.AddDate(0, 0, 7)}, Created: now, Modified: now, Sequence: 3},
		{UID: "02J@x", Summary: "Portes ouvertes", Start: time.Date(2026, 10, 10, 0, 0, 0, 0, paris),
			End: time.Date(2026, 10, 12, 0, 0, 0, 0, paris), AllDay: true, TZ: paris, Modified: now, Class: ClassPrivate,
			RRule: "FREQ=YEARLY;UNTIL=20301010", ExDates: []time.Time{time.Date(2027, 10, 10, 0, 0, 0, 0, paris)}},
		{UID: "03J@x", Summary: "UTC", Start: now, End: now.Add(time.Hour), TZ: time.UTC, Modified: now},
	}}
	out, cal := render(t, c)
	evs := cal.Events()
	if len(evs) != 3 {
		t.Fatalf("events: %d", len(evs))
	}
	e := evs[0]
	if e.Id() != "01J@x" || e.GetProperty(ical.ComponentPropertyDescription).Value != desc {
		t.Fatalf("event 0 does not round-trip: %s", out)
	}
	if got, err := e.GetStartAt(); err != nil || !got.Equal(start) {
		t.Fatalf("dtstart %v %v", got, err)
	}
	if r := e.GetProperty(ical.ComponentPropertyRrule); r == nil || r.Value != "FREQ=WEEKLY;BYDAY=TU" {
		t.Fatal("rrule lost")
	}
	if !strings.Contains(out, "DTSTART;TZID=Europe/Paris:20261006T180000\r\n") ||
		!strings.Contains(out, "EXDATE;TZID=Europe/Paris:20261013T180000\r\n") || !strings.Contains(out, "SEQUENCE:2\r\n") {
		t.Fatalf("zoned times: %s", out)
	}
	if got, err := evs[1].GetAllDayStartAt(); err != nil || got.Day() != 10 {
		t.Fatalf("all-day start %v %v", got, err)
	}
	if !strings.Contains(out, "DTEND;VALUE=DATE:20261012\r\n") || !strings.Contains(out, "EXDATE;VALUE=DATE:20271010\r\n") ||
		!strings.Contains(out, "CLASS:PRIVATE\r\n") || !strings.Contains(out, "DTSTART:20261006T120000Z\r\n") {
		t.Fatalf("all-day / utc: %s", out)
	}
	tzs := 0
	for _, comp := range cal.Components {
		if tz, ok := comp.(*ical.VTimezone); ok {
			tzs++
			if tz.GetProperty(ical.ComponentPropertyTzid).Value != "Europe/Paris" {
				t.Fatal("tzid")
			}
		}
	}
	if tzs != 1 || !strings.Contains(out, "RRULE:FREQ=YEARLY;BYMONTH=3;BYDAY=-1SU\r\n") ||
		!strings.Contains(out, "RRULE:FREQ=YEARLY;BYMONTH=10;BYDAY=-1SU\r\n") ||
		!strings.Contains(out, "DTSTART:20250330T020000\r\n") || !strings.Contains(out, "DTSTART:20251026T030000\r\n") {
		t.Fatalf("vtimezone: %s", out)
	}
}

func TestTimezoneVariants(t *testing.T) {
	now := time.Date(2026, 10, 6, 12, 0, 0, 0, time.UTC)
	ev := func(loc string, y int) Event {
		l, err := time.LoadLocation(loc)
		if err != nil {
			t.Fatal(err)
		}
		s := time.Date(y, 6, 1, 10, 0, 0, 0, l)
		return Event{UID: loc, Start: s, End: s.Add(time.Hour), TZ: l, Modified: now}
	}
	// Tokyo has no DST: one fixed observance.
	out, _ := render(t, Calendar{Now: now, Events: []Event{ev("Asia/Tokyo", 2026)}})
	if !strings.Contains(out, "DTSTART:19700101T000000\r\nTZOFFSETFROM:+0900\r\nTZOFFSETTO:+0900") {
		t.Fatalf("fixed zone: %s", out)
	}
	// New York changed its rules in 2007: explicit observances before, yearly rules after.
	out, _ = render(t, Calendar{Now: now, Events: []Event{ev("America/New_York", 2005)}})
	if !strings.Contains(out, "DTSTART:20041031T020000\r\n") || !strings.Contains(out, "DTSTART:20070311T020000\r\n") ||
		!strings.Contains(out, "RRULE:FREQ=YEARLY;BYMONTH=3;BYDAY=2SU\r\n") || !strings.Contains(out, "TZOFFSETTO:-0400") {
		t.Fatalf("rule change: %s", out)
	}
	// Sao Paulo abolished DST in 2019: explicit observances only.
	out, _ = render(t, Calendar{Now: now, Events: []Event{ev("America/Sao_Paulo", 2018), ev("America/Sao_Paulo", 2017)}})
	if strings.Contains(out, "RRULE:FREQ=YEARLY") || !strings.Contains(out, "DTSTART:20190217T000000\r\n") ||
		strings.Count(out, "BEGIN:VTIMEZONE") != 1 {
		t.Fatalf("abolished dst: %s", out)
	}
}

func TestFoldAndEscape(t *testing.T) {
	if Escape("a\\b;c,d\r\ne\rf") != `a\\b\;c\,d\ne\nf` {
		t.Fatal(Escape("a\\b;c,d\r\ne\rf"))
	}
	long := strings.Repeat("€", 60)
	f := fold("X:" + long)
	if strings.ReplaceAll(f, "\r\n ", "") != "X:"+long {
		t.Fatal("unfold mismatch")
	}
	for _, l := range strings.Split(f, "\r\n") {
		if len(l) > maxLine {
			t.Fatal("too long")
		}
	}
	if offset(-12600) != "-0330" || offset(3600) != "+0100" {
		t.Fatal("offset")
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("boom") }

func TestWriteError(t *testing.T) {
	evs := make([]Event, 200)
	for i := range evs {
		evs[i] = Event{UID: "x", Summary: strings.Repeat("x", 200), Start: time.Now(), End: time.Now(), TZ: time.UTC}
	}
	if err := Write(failWriter{}, Calendar{Events: evs}); err == nil {
		t.Fatal("expected error")
	}
	if err := Write(failWriter{}, Calendar{}); err == nil {
		t.Fatal("expected flush error")
	}
}
