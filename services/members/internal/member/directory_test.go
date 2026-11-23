package member_test

import (
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
	"github.com/Atelier-Epita/intranet/services/members/internal/testenv"
)

func TestPublicDirectory(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(admin)
	ada := create(t, e, member.Input{FirstName: "Ada", LastName: "Lovelace", PersonalEmail: "ada@perso.fr"})
	alan := create(t, e, member.Input{FirstName: "Alan", LastName: "Turing"})
	gone := create(t, e, member.Input{FirstName: "Grace", LastName: "Hopper"})
	if _, err := e.Members.Erase(ctx, gone.ID, true); err != nil {
		t.Fatal(err)
	}
	// A member without a display name is shown by first and last name.
	if _, err := e.Store.Members.UpdateOne(ctx, bson.D{{Key: "_id", Value: alan.ID}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "display_name", Value: ""}}}}); err != nil {
		t.Fatal(err)
	}
	all := authzclient.Scope{All: true}

	es, err := e.Members.PublicDirectory(ctx, member.DirectoryFilter{Scope: all}, "", 10)
	if err != nil || len(es) != 2 {
		t.Fatalf("erased member listed: %v %+v", err, es)
	}
	names := map[string]string{}
	for _, en := range es {
		names[en.ID] = en.DisplayName
	}
	if names[ada.ID] != "Ada Lovelace" || names[alan.ID] != "Alan Turing" {
		t.Fatalf("names: %+v", names)
	}

	tests := []struct {
		name  string
		f     member.DirectoryFilter
		after string
		want  int
	}{
		{"ids", member.DirectoryFilter{IDs: []string{ada.ID, gone.ID}, Scope: all}, "", 1},
		{"query", member.DirectoryFilter{Query: "turing", Scope: all}, "", 1},
		{"after last", member.DirectoryFilter{Scope: all}, es[1].ID, 0},
		{"empty scope", member.DirectoryFilter{}, "", 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := e.Members.PublicDirectory(ctx, tc.f, tc.after, 10)
			if err != nil || len(got) != tc.want {
				t.Fatalf("got %v %+v, want %d", err, got, tc.want)
			}
		})
	}
}

// TestStoreUnavailable checks that store failures surface as unavailable problems.
func TestStoreUnavailable(t *testing.T) {
	e := testenv.New(t)
	v := create(t, e, member.Input{FirstName: "Ada", LastName: "Lovelace"})
	ctx, cancel := context.WithCancel(testenv.As(admin))
	cancel()
	all := authzclient.Scope{All: true}
	calls := map[string]func() error{
		"directory": func() error {
			_, err := e.Members.PublicDirectory(ctx, member.DirectoryFilter{Scope: all}, "", 10)
			return err
		},
		"list": func() error { _, err := e.Members.List(ctx, member.Filter{Scope: all}, "", 10); return err },
		"each": func() error {
			return e.Members.Each(ctx, member.Filter{Scope: all}, func(member.View) error { return nil })
		},
		"load": func() error { _, err := e.Members.Load(ctx, v.ID); return err },
		"provisionings": func() error {
			_, err := e.Members.ListProvisionings(ctx, "", 10)
			return err
		},
		"retry":  func() error { _, err := e.Members.Retry(ctx, "nope"); return err },
		"audit":  func() error { return e.Members.AuditRead(ctx, "members.member.read", member.ARN(v.ID).String()) },
		"create": func() error { _, err := e.Members.Create(ctx, member.Input{FirstName: "B", LastName: "C"}); return err },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			if err := call(); code(err) != "unavailable" {
				t.Fatalf("got %v, want unavailable", err)
			}
		})
	}
}
