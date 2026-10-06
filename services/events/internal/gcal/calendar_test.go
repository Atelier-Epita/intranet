package gcal

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/events/internal/event"
	"github.com/Atelier-Epita/intranet/services/events/internal/testenv"
)

var paris, _ = time.LoadLocation("Europe/Paris")

func TestGoogleID(t *testing.T) {
	id := GoogleID("01JABCDEFGHJKMNPQRSTVWXYZ0")
	if !regexp.MustCompile(`^[0-9a-v]{5,1000}$`).MatchString(id) || id != GoogleID("01jabcdefghjkmnpqrstvwxyz0") {
		t.Fatalf("google id %q", id)
	}
}

func TestFromEvent(t *testing.T) {
	start := time.Date(2026, 10, 6, 16, 0, 0, 0, time.UTC)
	base := event.Event{ID: "E1", Details: event.Details{Title: "T", Description: "D", Location: "L",
		StartsAt: start, EndsAt: start.Add(2 * time.Hour), Timezone: "Europe/Paris"}}
	single := FromEvent(base)
	if single.SourceID != "E1" || single.Start.Location().String() != "Europe/Paris" || single.Recurrence != nil {
		t.Fatalf("single %+v", single)
	}
	ex := []time.Time{start.AddDate(0, 0, 7), start.AddDate(0, 0, 14)}
	cases := []struct {
		name   string
		tz     string
		allDay bool
		ex     []time.Time
		want   []string
	}{
		{"rule only", "Europe/Paris", false, nil, []string{"RRULE:FREQ=WEEKLY"}},
		{"zoned", "Europe/Paris", false, ex,
			[]string{"RRULE:FREQ=WEEKLY", "EXDATE;TZID=Europe/Paris:20261013T180000,20261020T180000"}},
		{"utc", "UTC", false, ex[:1], []string{"RRULE:FREQ=WEEKLY", "EXDATE:20261013T160000Z"}},
		{"all day", "Europe/Paris", true, ex[:1], []string{"RRULE:FREQ=WEEKLY", "EXDATE;VALUE=DATE:20261013"}},
	}
	for _, c := range cases {
		e := base
		e.Timezone, e.AllDay = c.tz, c.allDay
		e.Recurrence = &event.Recurrence{RRule: "FREQ=WEEKLY", ExDates: c.ex}
		if got := FromEvent(e).Recurrence; !slices.Equal(got, c.want) {
			t.Errorf("%s: %q", c.name, got)
		}
	}
}

func TestFake(t *testing.T) {
	f := NewFake(testenv.Logger())
	ctx := context.Background()
	if f.Put(ctx, "g1", Event{SourceID: "E1"}) != nil || f.Len() != 1 {
		t.Fatal("put")
	}
	if e, ok := f.Get("g1"); !ok || e.SourceID != "E1" {
		t.Fatal("get")
	}
	if f.Delete(ctx, "g1") != nil || f.Len() != 0 || f.PutCalls != 1 || f.DelCalls != 1 {
		t.Fatal("delete")
	}
	boom := errors.New("boom")
	f.SetFailures(boom, boom)
	if !errors.Is(f.Put(ctx, "g", Event{}), boom) || !errors.Is(f.Delete(ctx, "g"), boom) {
		t.Fatal("failures")
	}
	quiet := NewFake(nil)
	if quiet.Put(ctx, "g", Event{}) != nil || quiet.Delete(ctx, "g") != nil {
		t.Fatal("nil logger")
	}
}
