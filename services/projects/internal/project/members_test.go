package project_test

import (
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/services/projects/internal/clients"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/testenv"
	"github.com/Atelier-Epita/intranet/services/projects/internal/work"
)

func clientsInput(name string) clients.RoleInput { return clients.RoleInput{Name: name} }

func productInput(name string) work.ProductPatch {
	q := 1
	return work.ProductPatch{Name: &name, Quantity: &q}
}

func TestMembershipSync(t *testing.T) {
	e := testenv.New(t)
	p := e.Create(t, testenv.Owner, "Décor")
	ctx := testenv.Service()
	assign := func(id, role, user string, active bool) {
		t.Helper()
		if err := e.Projects.AssignmentChanged(ctx, project.Assignment{ID: id, RoleID: role, SubjectKind: "user", SubjectID: user, Active: active}); err != nil {
			t.Fatal(err)
		}
	}
	// Known role (provisioned): member added.
	assign("A1", p.Roles.ParticipantID, testenv.Member, true)
	if got := e.Reload(t, p.ID).MemberIDs; !slices.Equal(got, []string{testenv.Owner, testenv.Member}) {
		t.Fatalf("members %v", got)
	}
	if n := len(e.Published(t, project.Topic, project.EventMemberAdded)); n != 1 {
		t.Fatalf("member_added %d", n)
	}
	// Same user through a second role, then one removal: still a member.
	custom := clients.Role{ID: "01JCUSTOMROLE0000000000000", Name: "Couturière", Scope: "project", ProjectID: p.ID}
	e.Roles.Add(custom)
	assign("A2", custom.ID, testenv.Member, true)
	assign("A1", p.Roles.ParticipantID, testenv.Member, false)
	if got := e.Reload(t, p.ID).MemberIDs; !slices.Contains(got, testenv.Member) {
		t.Fatalf("member lost %v", got)
	}
	// Deleting the custom role ends its memberships.
	if err := e.Projects.RoleChanged(ctx, project.RoleEvent{ID: custom.ID, Scope: "project", ProjectID: p.ID, Deleted: true}); err != nil {
		t.Fatal(err)
	}
	if got := e.Reload(t, p.ID).MemberIDs; !slices.Equal(got, []string{testenv.Owner}) {
		t.Fatalf("after role deletion %v", got)
	}
	if n := len(e.Published(t, project.Topic, project.EventMemberRemoved)); n != 1 {
		t.Fatalf("member_removed %d", n)
	}
	// Global roles, API keys, unknown roles and unknown projects are ignored.
	e.Roles.Add(clients.Role{ID: "01JGLOBALROLE0000000000000", Scope: "global"})
	assign("A3", "01JGLOBALROLE0000000000000", testenv.Member, true)
	assign("A4", "01JUNKNOWNROLE000000000000", testenv.Member, true)
	if err := e.Projects.AssignmentChanged(ctx, project.Assignment{ID: "A5", RoleID: custom.ID, SubjectKind: "api_key", SubjectID: "k"}); err != nil {
		t.Fatal(err)
	}
	if err := e.Projects.RoleChanged(ctx, project.RoleEvent{ID: "01JOTHERROLE00000000000000", Scope: "project", ProjectID: "01JMISSINGPROJECT000000000"}); err != nil {
		t.Fatal(err)
	}
	assign("A6", "01JOTHERROLE00000000000000", testenv.Member, true)
	if got := e.Reload(t, p.ID).MemberIDs; len(got) != 1 {
		t.Fatalf("ignored events changed members %v", got)
	}
	if err := e.Projects.RoleChanged(ctx, project.RoleEvent{ID: "01JGLOBAL20000000000000000", Scope: "global"}); err != nil {
		t.Fatal(err)
	}
	// authz down while resolving an unseen role: retried by the consumer.
	e.Roles.Fail = true
	if err := e.Projects.AssignmentChanged(ctx, project.Assignment{ID: "A7", RoleID: "01JNEVERSEEN00000000000000", SubjectKind: "user", SubjectID: testenv.Member, Active: true}); err == nil {
		t.Fatal("authz error swallowed")
	}
}

func TestEraseMember(t *testing.T) {
	e := testenv.New(t)
	own := e.Create(t, testenv.Owner, "Mien")
	other := e.Create(t, testenv.Member, "Autre")
	ctx := testenv.Service()
	if err := e.Projects.AssignmentChanged(ctx, project.Assignment{ID: "B1", RoleID: other.Roles.ParticipantID, SubjectKind: "user", SubjectID: testenv.Owner, Active: true}); err != nil {
		t.Fatal(err)
	}
	if err := e.Projects.EraseMember(ctx, testenv.Owner); err != nil {
		t.Fatal(err)
	}
	got := e.Reload(t, own.ID)
	if !got.OwnerErased || len(got.MemberIDs) != 0 || got.IsOwner(testenv.Owner) {
		t.Fatalf("owned project %+v", got)
	}
	if m := e.Reload(t, other.ID).MemberIDs; !slices.Equal(m, []string{testenv.Member}) {
		t.Fatalf("other project members %v", m)
	}
	// A late assignment event does not bring the erased owner back as owner.
	if err := e.Projects.SyncMembers(ctx, own.ID); err != nil || len(e.Reload(t, own.ID).MemberIDs) != 0 {
		t.Fatalf("resync %v", err)
	}
	if err := e.Projects.EraseMember(ctx, testenv.Owner); err != nil {
		t.Fatal("erasure not idempotent:", err)
	}
}
