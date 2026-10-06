package jobs_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/jobs"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

func TestFunc(t *testing.T) {
	var kind principal.Kind
	j := jobs.Job{Name: "x", Run: func(ctx context.Context) (int, error) {
		kind = principal.FromContext(ctx).Kind
		return 2, errors.New("partial")
	}}
	if err := jobs.Func(j, testenv.Logger())(context.Background()); err == nil || kind != principal.KindService {
		t.Fatalf("func %v %s", err, kind)
	}
}

func TestAll(t *testing.T) {
	e := testenv.New(t)
	e.Ongoing(t, e.MemberInput(e.Items(1)...))
	e.Person(t)
	e.Clock.Advance(80 * time.Hour)
	all := jobs.All(e.Sheets, e.Persons, sheet.ReminderOffsets{DueSoon: time.Hour, OverdueAfter: time.Hour})
	if len(all) != 5 {
		t.Fatalf("jobs %d", len(all))
	}
	for _, j := range all {
		if err := jobs.Func(j, testenv.Logger())(context.Background()); err != nil {
			t.Fatalf("%s: %v", j.Name, err)
		}
	}
	if len(e.Published(t, "borrowing.reminder.v1", sheet.EventOverdue)) != 1 || len(e.Published(t, "borrowing.person.v1", "borrowing.person.archived")) != 1 {
		t.Fatal("jobs did not run")
	}
}
