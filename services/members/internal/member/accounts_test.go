package member_test

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/members/internal/member"
	"github.com/Atelier-Epita/intranet/services/members/internal/testenv"
)

func TestWorkspaceAddress(t *testing.T) {
	e := testenv.New(t)
	for _, tc := range []struct{ first, last, want string }{
		{"李", "王", "membre"},
		{"李", "Martin", "membre.martin"},
		{"Zoé", "王", "zoe"},
	} {
		if v := create(t, e, member.Input{FirstName: tc.first, LastName: tc.last}); v.WorkspaceEmail != tc.want+"@"+testenv.Domain {
			t.Errorf("%s %s: %s, want %s", tc.first, tc.last, v.WorkspaceEmail, tc.want)
		}
	}
	e.Workspace.Taken["jean.petit@"+testenv.Domain] = true
	for i := 2; i <= 20; i++ {
		e.Workspace.Taken["jean.petit"+strconv.Itoa(i)+"@"+testenv.Domain] = true
	}
	_, err := e.Members.Create(testenv.As(admin), member.Input{FirstName: "Jean", LastName: "Petit"})
	if code(err) != "workspace_email_unavailable" {
		t.Fatalf("every address taken: %v", err)
	}
	if ps, err := e.Members.ListProvisionings(testenv.As(admin), "", 10); err != nil || len(ps) != 0 {
		t.Fatalf("provisioning left behind: %v %+v", err, ps)
	}
}

// TestWorkspaceOutage: a member whose account cannot be suspended or reactivated keeps its state.
func TestWorkspaceOutage(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(admin)
	v := create(t, e, member.Input{FirstName: "Léa", LastName: "Petit"})
	down := errors.New("down")

	e.Workspace.FailSuspend = down
	if _, err := e.Members.Delete(ctx, v.ID); code(err) != "unavailable" {
		t.Fatalf("delete: %v", err)
	}
	if _, err := e.Members.Erase(ctx, v.ID, true); code(err) != "unavailable" {
		t.Fatalf("erase: %v", err)
	}
	if m, err := e.Members.Load(ctx, v.ID); err != nil || m.DeletedAt != nil || m.ErasedAt != nil || m.LastName != "Petit" {
		t.Fatalf("member changed: %v %+v", err, m)
	}

	e.Workspace.FailSuspend = nil
	if _, err := e.Members.Delete(ctx, v.ID); err != nil {
		t.Fatal(err)
	}
	e.Workspace.FailSuspend = down
	if _, err := e.Members.Restore(ctx, v.ID); code(err) != "unavailable" {
		t.Fatalf("restore: %v", err)
	}
	if m, err := e.Members.Load(ctx, v.ID); err != nil || m.DeletedAt == nil {
		t.Fatalf("restored without its account: %v %+v", err, m)
	}
}

// TestPurgeRetries: a failed erasure is reported and done by the next run.
func TestPurgeRetries(t *testing.T) {
	e := testenv.New(t)
	v := create(t, e, member.Input{FirstName: "Max", LastName: "Durand"})
	if _, err := e.Members.Delete(testenv.As(admin), v.ID); err != nil {
		t.Fatal(err)
	}
	e.Clock.Advance(16 * 24 * time.Hour)
	e.Directory.FailDelete = errors.New("down")
	if n, err := e.Members.PurgeDue(context.Background()); n != 0 || code(err) != "unavailable" {
		t.Fatalf("provider down: %d %v", n, err)
	}
	e.Directory.FailDelete = nil
	if n, err := e.Members.PurgeDue(context.Background()); n != 1 || err != nil {
		t.Fatalf("next run: %d %v", n, err)
	}
}

func TestUpdateSites(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(admin)
	v := create(t, e, member.Input{FirstName: "Ana", LastName: "Lopez", SiteIDs: []string{"paris"}})
	sites := []string{"lyon", "paris"}
	if _, err := e.Members.Update(ctx, v.ID, member.Patch{SiteIDs: &sites}); err != nil {
		t.Fatal(err)
	}
	if m, err := e.Members.Load(ctx, v.ID); err != nil || !slices.Equal(m.SiteIDs, sites) {
		t.Fatalf("sites: %v %+v", err, m.SiteIDs)
	}
}
