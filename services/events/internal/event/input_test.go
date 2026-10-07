package event

import (
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

var paris, _ = time.LoadLocation("Europe/Paris")

func valid() Details {
	s := time.Date(2026, 10, 6, 18, 0, 0, 0, paris)
	return Details{Title: " Soirée ", StartsAt: s, EndsAt: s.Add(2 * time.Hour), SiteID: "paris",
		ItemIDs: []string{"01JABCDEFGHJKMNPQRSTVWXYZ0", "", "01JABCDEFGHJKMNPQRSTVWXYZ0"}}
}

func fields(t *testing.T, err error) map[string]string {
	t.Helper()
	if err == nil {
		return nil
	}
	return problem.From(err).Fields
}

func TestNormalizeDefaults(t *testing.T) {
	d := valid()
	if _, err := normalize(&d, "Europe/Paris"); err != nil {
		t.Fatal(err)
	}
	if d.Title != "Soirée" || d.Visibility != Private || d.Timezone != "Europe/Paris" || len(d.ItemIDs) != 1 ||
		d.StartsAt.Location() != time.UTC || d.Recurrence != nil {
		t.Fatalf("%+v", d)
	}
}

func TestNormalizeErrors(t *testing.T) {
	d := Details{Title: strings.Repeat("x", MaxTitle+1), SiteID: "Paris!", ProjectID: "nope", Visibility: "secret",
		ItemIDs: []string{"bad"}, Timezone: "Mars/Base", Location: strings.Repeat("y", MaxLocation+1),
		Recurrence: &Recurrence{RRule: "FREQ=SECONDLY"}}
	f := fields(t, func() error { _, err := normalize(&d, "UTC"); return err }())
	for _, k := range []string{"title", "site_id", "project_id", "visibility", "item_ids", "timezone", "starts_at",
		"ends_at", "location", "recurrence"} {
		if f[k] == "" {
			t.Errorf("missing field error %s in %v", k, f)
		}
	}
	d = valid()
	d.EndsAt = d.StartsAt.Add(MaxDuration + time.Hour)
	if f := fields(t, func() error { _, err := normalize(&d, "UTC"); return err }()); f["ends_at"] != "range" {
		t.Fatal("max duration")
	}
	d = valid()
	d.Recurrence = &Recurrence{RRule: "FREQ=WEEKLY;BYDAY=WE"}
	if f := fields(t, func() error { _, err := normalize(&d, "UTC"); return err }()); f["recurrence"] != "start_not_in_rule" {
		t.Fatalf("unsynchronised start: %v", f)
	}
	d = valid()
	d.Recurrence = &Recurrence{RRule: "FREQ=WEEKLY", ExDates: make([]time.Time, MaxExDates+1)}
	if f := fields(t, func() error { _, err := normalize(&d, "UTC"); return err }()); f["recurrence"] != "too_many_exdates" {
		t.Fatal("exdates limit")
	}
	d = valid()
	d.Timezone = "Local"
	if f := fields(t, func() error { _, err := normalize(&d, "UTC"); return err }()); f["timezone"] == "" {
		t.Fatal("Local timezone accepted")
	}
}

func TestNormalizeAllDayAndRecurrence(t *testing.T) {
	d := valid()
	d.AllDay = true
	d.Timezone = "Europe/Paris"
	d.StartsAt = time.Date(2026, 10, 10, 15, 0, 0, 0, paris)
	d.EndsAt = time.Date(2026, 10, 11, 9, 0, 0, 0, paris) // rounded up to the next midnight
	d.Recurrence = &Recurrence{RRule: "FREQ=YEARLY;COUNT=3",
		ExDates: []time.Time{time.Date(2027, 10, 10, 12, 0, 0, 0, paris), time.Date(2027, 10, 10, 13, 0, 0, 0, paris)}}
	s, err := normalize(&d, "UTC")
	if err != nil {
		t.Fatal(err)
	}
	if !d.StartsAt.Equal(time.Date(2026, 10, 10, 0, 0, 0, 0, paris)) || !d.EndsAt.Equal(time.Date(2026, 10, 12, 0, 0, 0, 0, paris)) {
		t.Fatalf("all-day bounds %v %v", d.StartsAt, d.EndsAt)
	}
	if len(d.Recurrence.ExDates) != 1 || !s.Recurring() || d.Recurrence.RRule != "FREQ=YEARLY;COUNT=3" {
		t.Fatalf("recurrence %+v", d.Recurrence)
	}
	d.EndsAt = d.StartsAt
	alignTimes(&d, paris)
	if !d.EndsAt.Equal(d.StartsAt.AddDate(0, 0, 1)) {
		t.Fatal("empty all-day span")
	}
	d.Recurrence = &Recurrence{RRule: " "}
	if _, err := normalize(&d, "UTC"); err != nil || d.Recurrence != nil {
		t.Fatal("blank rule clears the recurrence")
	}
}

func TestPatchApply(t *testing.T) {
	title, vis, all := "New", Public, true
	items := []string{"x"}
	now := time.Now()
	p := Patch{Title: &title, Visibility: &vis, AllDay: &all, ItemIDs: &items, StartsAt: &now, EndsAt: &now,
		Description: &title, Timezone: &title, SiteID: &title, Location: &title, ProjectID: &title,
		ExternalGuestsAllowed: &all, Recurrence: &Recurrence{}}
	d, f := p.Apply(valid())
	if d.Title != "New" || d.Visibility != Public || len(f) != 13 {
		t.Fatalf("%v %+v", f, d)
	}
	if _, f := (Patch{}).Apply(valid()); len(f) != 0 {
		t.Fatal("empty patch")
	}
}

func TestAccessAndModel(t *testing.T) {
	e := Event{ID: "E1", CreatedBy: "u1", Details: Details{SiteID: "paris", ProjectID: "P1", Visibility: Private, Timezone: "Nope"}}
	cases := []struct {
		a    Access
		want bool
	}{
		{Access{}, false}, {Access{All: true}, true}, {Access{UserID: "u1"}, true}, {Access{UserID: "u2"}, false},
		{Access{Sites: []string{"paris"}}, true}, {Access{Projects: []string{"P1"}}, true}, {Access{IDs: []string{"E1"}}, true},
	}
	for i, c := range cases {
		if c.a.CanRead(e) != c.want {
			t.Errorf("case %d", i)
		}
	}
	if (Access{All: true}).filter() != nil || len((Access{UserID: "u", Sites: []string{"s"}}).filter()) != 1 {
		t.Fatal("filter")
	}
	if e.TZ() != time.UTC || len(e.Parents()) != 2 || e.ARN().String() != "atl:events:paris:event/E1" {
		t.Fatal("model")
	}
	if v := e.View(); v.ItemIDs == nil {
		t.Fatal("view items")
	}
}
