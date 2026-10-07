package event_test

import (
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
	"github.com/Atelier-Epita/intranet/services/events/internal/testenv"
)

const (
	erased = "0b9c1f3e-1111-4a5b-8c9d-000000000001"
	other  = "0b9c1f3e-1111-4a5b-8c9d-000000000002"
)

func TestRemoveInvitee(t *testing.T) {
	env := testenv.New(t)
	ctx := context.Background()
	d := event.Details{Title: "Bureau", StartsAt: at(7, 19), EndsAt: at(7, 21), SiteID: "paris",
		Invitees: event.Invitees{UserIDs: []string{erased, other}}}
	a := create(t, env, "u1", d)
	b := create(t, env, "u1", d)
	gone := create(t, env, "u1", d)
	if err := env.Events.Delete(testenv.As("u1"), gone); err != nil {
		t.Fatal(err)
	}
	d.Invitees.UserIDs = []string{other}
	untouched := create(t, env, "u1", d)
	// A legacy event that would no longer validate is still cleaned.
	if _, err := env.Store.Calendar.UpdateOne(ctx, bson.D{{Key: "_id", Value: b.ID}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "title", Value: ""}}}}); err != nil {
		t.Fatal(err)
	}
	sctx := testenv.As("events")
	n, err := env.Events.RemoveInvitee(sctx, erased)
	if err != nil || n != 2 {
		t.Fatalf("removed %d %v", n, err)
	}
	for _, id := range []string{a.ID, b.ID} {
		e, err := env.Events.Load(ctx, id)
		if err != nil || len(e.Invitees.UserIDs) != 1 || e.Invitees.UserIDs[0] != other || e.Version != 2 {
			t.Fatalf("after erasure %+v %v", e.Invitees, err)
		}
	}
	if e, _ := env.Events.Load(ctx, untouched.ID); e.Version != 1 {
		t.Fatal("unrelated event updated")
	}
	// Idempotent.
	if n, err := env.Events.RemoveInvitee(sctx, erased); err != nil || n != 0 {
		t.Fatalf("second run %d %v", n, err)
	}
	_ = env.Store.Client.Disconnect(ctx)
	if _, err := env.Events.RemoveInvitee(sctx, erased); problem.From(err).Status != 503 {
		t.Fatalf("outage: %v", err)
	}
}

func TestCheckVersion(t *testing.T) {
	e := event.Event{Version: 3}
	stale, current := int64(2), int64(3)
	if event.CheckVersion(e, nil) != nil || event.CheckVersion(e, &current) != nil {
		t.Fatal("accepted versions rejected")
	}
	if err := event.CheckVersion(e, &stale); problem.From(err).Code != "version_conflict" {
		t.Fatalf("stale: %v", err)
	}
}
