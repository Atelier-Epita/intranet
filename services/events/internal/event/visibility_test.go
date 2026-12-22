package event_test

import (
	"context"
	"slices"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
	"github.com/Atelier-Epita/intranet/services/events/internal/testenv"
)

const (
	alice = "0b7c6d1e-1111-4a2b-9c3d-000000000001"
	role  = "01JABCDEFGHJKMNPQRSTVWXYZ1"
	prole = "01JABCDEFGHJKMNPQRSTVWXYZ2"
	proj  = "01JABCDEFGHJKMNPQRSTVWXYZ0"
)

// TestVisibilityQueryMatchesLevel checks that the MongoDB filter selects exactly the events
// Access.Level shows, for every visibility path, including legacy events without the flag.
func TestVisibilityQueryMatchesLevel(t *testing.T) {
	env := testenv.New(t)
	ctx := context.Background()
	base := func(title string) event.Details {
		return event.Details{Title: title, StartsAt: at(8, 10), EndsAt: at(8, 11), SiteID: "paris", Location: "Salle 1"}
	}
	yes := true
	mk := func(user string, d event.Details) event.Event { return env.Create(t, user, d) }
	pub := base("Public")
	pub.Visibility = event.Public
	byUser, byRole, byProjectRole, open, busy, project := base("User"), base("Role"), base("ProjectRole"), base("Open"),
		base("Busy"), base("Project")
	byUser.Invitees.UserIDs = []string{alice}
	byRole.Invitees.RoleIDs = []string{role}
	byProjectRole.Invitees.ProjectRoleIDs = []string{prole}
	open.InviteReadPrivateHolders = &yes
	busy.ShowAsBusy = true
	project.ProjectID = proj
	lyon := base("Lyon")
	lyon.SiteID = "lyon"
	lyon.InviteReadPrivateHolders = &yes
	events := []event.Event{mk("u1", pub), mk("u1", byUser), mk("u1", byRole), mk("u1", byProjectRole), mk("u1", open),
		mk("u1", busy), mk("u2", project), mk("u1", lyon), mk("u1", base("Legacy"))}
	if *events[1].InviteReadPrivateHolders {
		t.Fatal("new events must not invite read_private holders by default")
	}
	legacy := events[len(events)-1]
	if _, err := env.Store.Calendar.UpdateOne(ctx, bson.D{{Key: "_id", Value: legacy.ID}},
		bson.D{{Key: "$unset", Value: bson.D{{Key: "invite_read_private_holders", Value: ""}}}}); err != nil {
		t.Fatal(err)
	}
	for i := range events {
		events[i], _ = env.Events.Load(ctx, events[i].ID)
	}
	legacy = events[len(events)-1]
	if legacy.InviteReadPrivateHolders != nil {
		t.Fatal("legacy flag not unset")
	}
	readers := map[string]event.Access{
		"anonymous":       {},
		"creator":         {UserID: "u1"},
		"alice":           {UserID: alice},
		"role":            {RoleIDs: []string{role, "01JABCDEFGHJKMNPQRSTVWXYZ9"}},
		"project role":    {ProjectRoleIDs: []string{prole}},
		"read_private":    {ReadPrivate: authzclient.Scope{Sites: []string{"paris"}}},
		"read_private *":  {ReadPrivate: authzclient.Scope{All: true}},
		"manager project": {Manage: authzclient.Scope{Projects: []string{proj}}},
		"manager ids":     {Manage: authzclient.Scope{IDs: []string{events[2].ID}}},
		"manager *":       {Manage: authzclient.Scope{All: true}},
	}
	for name, a := range readers {
		var want []string
		for _, e := range events {
			if l := a.Level(e); l != event.Hidden {
				want = append(want, e.ID+map[bool]string{true: ":busy"}[l == event.Busy])
			}
		}
		list, err := env.Events.List(ctx, a, event.Filter{}, "", 100)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, e := range list {
			got = append(got, e.ID+map[bool]string{true: ":busy"}[e.Busy])
		}
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", name, got, want)
		}
	}
	// Spot checks of the expected rules.
	if l := (event.Access{ReadPrivate: authzclient.Scope{All: true}}).Level(legacy); l != event.Full {
		t.Fatal("legacy events stay visible to read_private holders")
	}
	if l := (event.Access{ReadPrivate: authzclient.Scope{All: true}}).Level(events[1]); l != event.Hidden {
		t.Fatal("read_private alone must not reveal an invitation-only event")
	}
	// Updating a legacy event keeps inviting read_private holders.
	title := "Legacy (renamed)"
	next, fields, err := env.Events.Apply(legacy, event.Patch{Title: &title})
	if err != nil || len(fields) != 1 || !next.InvitesReadPrivate() || next.InviteReadPrivateHolders == nil {
		t.Fatalf("legacy apply %+v %v", next, err)
	}
	// Busy occurrences are redacted.
	occ := occurrences(t, env, at(8, 0), at(9, 0), event.Access{}, event.Filter{}, 25)
	if len(occ) != 2 || !slices.ContainsFunc(occ, func(o event.Occurrence) bool { return o.Busy }) {
		t.Fatalf("anonymous occurrences %+v", occ)
	}
	for _, o := range occ {
		if o.Busy && (o.Title != event.BusyTitle || o.CreatedBy != "" || o.Location != "Salle 1") {
			t.Fatalf("busy occurrence %+v", o)
		}
	}
}
