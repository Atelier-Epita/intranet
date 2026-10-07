package event_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
	"github.com/Atelier-Epita/intranet/services/events/internal/testenv"
)

var paris, _ = time.LoadLocation("Europe/Paris")

func at(d, h int) time.Time { return time.Date(2026, 10, d, h, 0, 0, 0, paris) }

func create(t *testing.T, env *testenv.Env, user string, d event.Details) event.Event {
	t.Helper()
	ctx := testenv.As(user)
	e, err := env.Events.Prepare(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	if e, err = env.Events.Create(ctx, e); err != nil {
		t.Fatal(err)
	}
	return e
}

func occurrences(t *testing.T, env *testenv.Env, from, to time.Time, a event.Access, f event.Filter, limit int) []event.Occurrence {
	t.Helper()
	var out []event.Occurrence
	p := pagination.Params{Limit: limit}
	for {
		page, err := env.Events.Occurrences(context.Background(), from, to, a, f, p)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, page.Items...)
		if page.NextCursor == "" {
			return out
		}
		if p.After, err = pagination.Decode(page.NextCursor); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLifecycleAndOccurrences(t *testing.T) {
	env := testenv.New(t)
	weekly := create(t, env, "u1", event.Details{Title: "Soirée makers", StartsAt: at(6, 18), EndsAt: at(6, 20),
		SiteID: "paris", Visibility: event.Public, Recurrence: &event.Recurrence{RRule: "FREQ=WEEKLY"}})
	private := create(t, env, "u2", event.Details{Title: "Réunion bureau", StartsAt: at(7, 19), EndsAt: at(7, 21),
		SiteID: "paris", ProjectID: "01JABCDEFGHJKMNPQRSTVWXYZ0"})
	old := create(t, env, "u1", event.Details{Title: "Passé", StartsAt: at(1, 9), EndsAt: at(1, 10), SiteID: "paris",
		Visibility: event.Public})
	if weekly.Version != 1 || weekly.LastEnd != nil || weekly.CreatedBy != "u1" || *old.LastEnd != old.EndsAt {
		t.Fatalf("created %+v", weekly)
	}
	// Public window over 5 days: today and the next occurrences only.
	pub := occurrences(t, env, at(6, 0), at(11, 0), event.Access{}, event.Filter{}, 25)
	if len(pub) != 1 || pub[0].ID != weekly.ID+":"+itoa(at(6, 18).Unix()) || !pub[0].Recurring {
		t.Fatalf("public %+v", pub)
	}
	// Four weeks, paginated two by two, sorted by start.
	all := occurrences(t, env, at(1, 0), time.Date(2026, 11, 1, 0, 0, 0, 0, paris), event.Access{Manage: event.Scope{All: true}}, event.Filter{}, 2)
	if len(all) != 1+4+1 || all[0].EventID != old.ID || all[2].EventID != private.ID {
		t.Fatalf("all %d %+v", len(all), all)
	}
	for i := 1; i < len(all); i++ {
		if all[i].StartsAt.Before(all[i-1].StartsAt) {
			t.Fatal("not sorted")
		}
	}
	// DST: the 2026-10-27 occurrence is still at 18:00 local time (17:00 UTC).
	if last := all[len(all)-1]; last.StartsAt.Hour() != 18 || last.StartsAt.UTC().Hour() != 17 {
		t.Fatalf("dst %v", last.StartsAt)
	}
	mine := occurrences(t, env, at(1, 0), at(31, 0), event.Access{UserID: "u2"}, event.Filter{CreatedBy: "u2"}, 10)
	if len(mine) != 1 || mine[0].Visibility != event.Private {
		t.Fatalf("mine %+v", mine)
	}
	byProject := occurrences(t, env, at(1, 0), at(31, 0), event.Access{Manage: event.Scope{Projects: []string{private.ProjectID}}},
		event.Filter{Project: private.ProjectID}, 10)
	if len(byProject) != 1 {
		t.Fatal("project scope")
	}
	if _, err := env.Events.Occurrences(context.Background(), at(1, 0), at(2, 0), event.Access{}, event.Filter{},
		pagination.Params{Limit: 1, After: &pagination.Cursor{ID: "x", Key: "nan"}}); problem.From(err).Code != "invalid_cursor" {
		t.Fatal("bad cursor")
	}
	list, err := env.Events.List(context.Background(), event.Access{UserID: "u1"}, event.Filter{Site: "paris"}, "", 10)
	if err != nil || len(list) != 2 {
		t.Fatalf("list %d %v", len(list), err)
	}

	// Update: exclude an occurrence and rename.
	title := "Soirée makers (hebdo)"
	next, fields, err := env.Events.Apply(weekly, event.Patch{Title: &title,
		Recurrence: &event.Recurrence{RRule: "FREQ=WEEKLY;COUNT=4", ExDates: []time.Time{at(13, 18)}}})
	if err != nil || len(fields) != 2 {
		t.Fatal(err)
	}
	if next, err = env.Events.Update(testenv.As("u1"), next, fields); err != nil || next.Version != 2 || next.LastEnd == nil {
		t.Fatalf("update %v %+v", err, next)
	}
	if _, err := env.Events.Update(testenv.As("u1"), weekly, fields); problem.From(err).Code != "concurrent_modification" {
		t.Fatalf("stale update: %v", err)
	}
	if same, err := env.Events.Update(testenv.As("u1"), next, nil); err != nil || same.Version != 2 {
		t.Fatal("no-op update")
	}
	if _, _, err := env.Events.Apply(next, event.Patch{Title: new(string)}); problem.From(err).Status != 422 {
		t.Fatal("invalid patch")
	}
	occ := occurrences(t, env, at(1, 0), time.Date(2026, 12, 1, 0, 0, 0, 0, paris), event.Access{}, event.Filter{}, 25)
	if len(occ) != 1+3 || occ[1].Title != title {
		t.Fatalf("after update %+v", occ)
	}

	// Delete then purge.
	if err := env.Events.Delete(testenv.As("u1"), next); err != nil {
		t.Fatal(err)
	}
	if _, err := env.Events.Load(context.Background(), next.ID); problem.From(err).Code != "event_not_found" {
		t.Fatal("deleted event loaded")
	}
	if n, err := env.Events.PurgeDue(context.Background()); err != nil || n != 0 {
		t.Fatal("purged too early")
	}
	env.Clock.Set(env.Clock.Now().Add(25 * time.Hour))
	if n, err := env.Events.PurgeDue(context.Background()); err != nil || n != 1 {
		t.Fatalf("purge %d %v", n, err)
	}
	evs, _ := env.Store.Events.Load(context.Background(), next.ID, 0)
	if len(evs) != 3 || evs[2].Type != event.EventDeleted {
		t.Fatalf("event log %+v", evs)
	}
	n, _ := env.Store.DB.Collection(outbox.Collection).CountDocuments(context.Background(), bson.D{{Key: "topic", Value: event.Topic}})
	if n != 3+2 {
		t.Fatalf("published events %d", n)
	}
}

func TestPrepareErrorsAndUnavailable(t *testing.T) {
	env := testenv.New(t)
	if _, err := env.Events.Prepare(testenv.As("u1"), event.Details{}); problem.From(err).Status != 422 {
		t.Fatal("validation")
	}
	if _, err := env.Events.Load(context.Background(), "missing"); problem.From(err).Status != 404 {
		t.Fatal("missing")
	}
	_ = env.Store.Client.Disconnect(context.Background())
	ctx := testenv.As("u1")
	e, _ := env.Events.Prepare(ctx, event.Details{Title: "x", StartsAt: at(6, 1), EndsAt: at(6, 2), SiteID: "paris"})
	if _, err := env.Events.Create(ctx, e); problem.From(err).Status != 503 {
		t.Fatalf("create down: %v", err)
	}
	if _, err := env.Events.Load(ctx, "x"); problem.From(err).Status != 503 {
		t.Fatal("load down")
	}
	if _, err := env.Events.List(ctx, event.Access{}, event.Filter{}, "", 1); problem.From(err).Status != 503 {
		t.Fatal("list down")
	}
	if _, err := env.Events.Occurrences(ctx, at(1, 0), at(2, 0), event.Access{}, event.Filter{}, pagination.Params{Limit: 1}); err == nil {
		t.Fatal("occurrences down")
	}
	if _, err := env.Events.PurgeDue(ctx); err == nil {
		t.Fatal("purge down")
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
