package event

import (
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	alice = "0b7c6d1e-1111-4a2b-9c3d-000000000001"
	role  = "01JABCDEFGHJKMNPQRSTVWXYZ1"
	prole = "01JABCDEFGHJKMNPQRSTVWXYZ2"
)

func ptr[T any](v T) *T { return &v }

func TestLevel(t *testing.T) {
	priv := Event{ID: "E1", CreatedBy: "owner", Details: Details{SiteID: "paris", ProjectID: "P1", Visibility: Private,
		Invitees:                 Invitees{UserIDs: []string{alice}, RoleIDs: []string{role}, ProjectRoleIDs: []string{prole}},
		InviteReadPrivateHolders: ptr(false)}}
	closed := priv
	closed.Invitees = Invitees{}
	busy := closed
	busy.ShowAsBusy = true
	legacy := closed
	legacy.InviteReadPrivateHolders = nil
	open := closed
	open.InviteReadPrivateHolders = ptr(true)
	pub := closed
	pub.Visibility = Public
	cases := []struct {
		name string
		a    Access
		e    Event
		want Level
	}{
		{"public anonymous", Access{}, pub, Full},
		{"private anonymous", Access{}, closed, Hidden},
		{"busy anonymous", Access{}, busy, Busy},
		{"creator", Access{UserID: "owner"}, busy, Full},
		{"invited user", Access{UserID: alice}, priv, Full},
		{"uninvited user", Access{UserID: "bob"}, priv, Hidden},
		{"invited role", Access{RoleIDs: []string{"x", role}}, priv, Full},
		{"invited project role", Access{ProjectRoleIDs: []string{prole}}, priv, Full},
		{"other role", Access{RoleIDs: []string{prole}}, priv, Hidden},
		{"manager by site", Access{Manage: Scope{Sites: []string{"paris"}}}, closed, Full},
		{"manager by project", Access{Manage: Scope{Projects: []string{"P1"}}}, closed, Full},
		{"manager by id", Access{Manage: Scope{IDs: []string{"E1"}}}, closed, Full},
		{"manager everywhere", Access{Manage: Scope{All: true}}, closed, Full},
		{"manager elsewhere", Access{Manage: Scope{Sites: []string{"lyon"}}}, busy, Busy},
		{"read_private not invited", Access{ReadPrivate: Scope{All: true}}, closed, Hidden},
		{"read_private not invited busy", Access{ReadPrivate: Scope{All: true}}, busy, Busy},
		{"read_private invited", Access{ReadPrivate: Scope{Sites: []string{"paris"}}}, open, Full},
		{"read_private legacy", Access{ReadPrivate: Scope{Projects: []string{"P1"}}}, legacy, Full},
		{"read_private out of scope", Access{ReadPrivate: Scope{Sites: []string{"lyon"}}}, open, Hidden},
	}
	for _, c := range cases {
		if got := c.a.Level(c.e); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestViewAndRedacted(t *testing.T) {
	e := Event{ID: "E1", Version: 3, CreatedBy: "owner", Details: Details{Title: "Secret", Description: "d", SiteID: "paris",
		Location: "Salle 1", ItemIDs: []string{"I1"}, ProjectID: "P1", Visibility: Private, ExternalGuestsAllowed: true,
		Invitees: Invitees{UserIDs: []string{alice}}, ShowAsBusy: true, Timezone: "Europe/Paris"}}
	v, ok := Access{}.View(e)
	if !ok || !v.Busy || v.Title != BusyTitle || v.Description != "" || v.CreatedBy != "" || v.ProjectID != "" ||
		v.ExternalGuestsAllowed || len(v.Invitees.UserIDs) != 0 || v.Location != "Salle 1" || v.ItemIDs[0] != "I1" ||
		v.Version != 3 || *v.InviteReadPrivateHolders {
		t.Fatalf("busy view %+v", v)
	}
	if v, ok := (Access{UserID: "owner"}).View(e); !ok || v.Busy || v.Title != "Secret" {
		t.Fatalf("full view %+v", v)
	}
	e.ShowAsBusy = false
	if _, ok := (Access{}).View(e); ok {
		t.Fatal("hidden event viewed")
	}
}

func TestFilter(t *testing.T) {
	if (Access{Manage: Scope{All: true}}).filter() != nil {
		t.Fatal("manage all must not filter")
	}
	full := Access{UserID: "u", RoleIDs: []string{role}, ProjectRoleIDs: []string{prole},
		Manage: Scope{Sites: []string{"s"}, Projects: []string{"p"}, IDs: []string{"i"}}, ReadPrivate: Scope{Sites: []string{"s"}}}
	or := full.filter()[0].Value.(bson.A)
	// public, busy, creator, invited user, role, project role, 3 manage conditions, read_private.
	if len(or) != 10 {
		t.Fatalf("conditions %d", len(or))
	}
	if n := len((Access{ReadPrivate: Scope{All: true}}).filter()[0].Value.(bson.A)); n != 3 {
		t.Fatalf("read_private everywhere %d", n)
	}
	if n := len((Access{}).filter()[0].Value.(bson.A)); n != 2 {
		t.Fatalf("anonymous %d", n)
	}
}

func TestNormalizeInvitees(t *testing.T) {
	d := valid()
	d.Invitees = Invitees{UserIDs: []string{" " + strings.ToUpper(alice), alice, ""}, RoleIDs: []string{role, role},
		ProjectRoleIDs: []string{prole}}
	if _, err := normalize(&d, "UTC"); err != nil {
		t.Fatal(err)
	}
	if len(d.Invitees.UserIDs) != 1 || d.Invitees.UserIDs[0] != alice || len(d.Invitees.RoleIDs) != 1 {
		t.Fatalf("invitees %+v", d.Invitees)
	}
	d = valid()
	many := make([]string, MaxInvitedRoles+1)
	for i := range many {
		many[i] = "01JABCDEFGHJKMNPQRSTVWX" + string(rune('A'+i/26)) + string(rune('A'+i%26)) + "0"
	}
	d.Invitees = Invitees{UserIDs: []string{"u1"}, RoleIDs: []string{"nope"}, ProjectRoleIDs: many}
	f := fields(t, func() error { _, err := normalize(&d, "UTC"); return err }())
	for _, k := range []string{"invitees.user_ids", "invitees.role_ids", "invitees.project_role_ids"} {
		if f[k] != "invalid" {
			t.Errorf("missing %s in %v", k, f)
		}
	}
}
